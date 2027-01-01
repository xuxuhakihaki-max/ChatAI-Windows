package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"
	"testing"
)

func TestWindowsPermissionTokenLevels(t *testing.T) {
	for _, raw := range []uint32{0, 1, 0xffffffff} {
		elevated, err := readWindowsElevation(func(value, count *uint32) error { *value = raw; *count = 4; return nil })
		if err != nil || elevated != (raw != 0) {
			t.Fatalf("DWORD=%d: elevated=%v err=%v", raw, elevated, err)
		}
		label := "quyền thường"
		if raw != 0 {
			label = "Administrator"
		}
		msg := describeWindowsFailure("SendInput", syscall.Errno(5), elevated, err).Error()
		if !strings.Contains(msg, label) || !strings.Contains(msg, "Win32 5") {
			t.Fatal(msg)
		}
	}
}

func TestWindowsPermissionReportsTokenErrorSeparately(t *testing.T) {
	for _, tt := range []struct {
		size  uint32
		cause error
		want  string
	}{
		{0, syscall.Errno(998), "Win32 998"},
		{2, nil, "2 byte"},
	} {
		elevated, err := readWindowsElevation(func(value, count *uint32) error { *value = 1; *count = tt.size; return tt.cause })
		if elevated || err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Fatal(elevated, err)
		}
		opErr := &os.PathError{Op: "start", Path: "private-data", Err: syscall.Errno(740)}
		msg := describeWindowsFailure("CreateProcessW", opErr, elevated, err).Error()
		for _, key := range []string{"CreateProcessW", "Win32 740", "GetTokenInformation", tt.want} {
			if !strings.Contains(msg, key) {
				t.Fatal(msg)
			}
		}
		if strings.Contains(msg, "private-data") || strings.Contains(msg, "quyền thường") {
			t.Fatal(msg)
		}
	}
	if strings.Contains(winErrorDetail(syscall.Errno(0)), "Win32") {
		t.Fatal("invented a last-error code")
	}
}

func TestWindowsPermissionUIADoesNotBlockWebOpen(t *testing.T) {
	c, _, _ := demoAgent()
	r := c.run(t.Context(), "mở youtube", 0, "")
	if !r.Quick || r.Permit == "" {
		t.Fatal("quick command lost its permit")
	}
	failure := errors.New("UI Automation: Win32 5")
	protected := screen{accessErr: failure, Password: true}
	open := agentAction{Tool: "window_system", Action: "open", Target: "YouTube"}
	if detail, err := open.policy(protected); err != nil || detail == "" {
		t.Fatal("lost the existing approval path", detail, err)
	}
	for _, action := range []string{"type", "click", "hotkey"} {
		if _, err := (agentAction{Tool: "input_control", Action: action}).policy(protected); !errors.Is(err, failure) {
			t.Fatal(action, err)
		}
	}
	if _, err := (agentAction{Tool: "window_system", Action: "open", Target: "cmd"}).policy(protected); err == nil {
		t.Fatal("blocked target accepted")
	}
}

// Exercise the HTTPS route without starting any real application.
func TestWindowsPermissionPairedLANYouTube(t *testing.T) {
	a := phoneTestApp(t)
	a.agent, _, _ = demoAgent()
	const body = `{"Text":"mở youtube","Epoch":0}`
	if w := lanCall(a, "/api/agent/run", body, ""); w.Code != 401 {
		t.Fatal("unpaired", w.Code)
	}
	key := pairFixture(t, a, fmt.Sprintf(`{"pin":%q}`, a.lan.pin))
	w := lanCall(a, "/api/agent/run", body, key)
	var reply agentReply
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &reply) != nil || !reply.Quick || reply.Permit == "" {
		t.Fatal("paired command rejected", w.Code)
	}
	_, release, ok := a.agent.claimQuick(t.Context(), reply.Permit, "mở youtube")
	if !ok {
		t.Fatal("valid permit rejected")
	}
	release()
	if _, _, ok = a.agent.claimQuick(t.Context(), reply.Permit, "mở youtube"); ok {
		t.Fatal("replay allowed")
	}
}
