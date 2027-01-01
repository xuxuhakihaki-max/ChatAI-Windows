package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Opt in explicitly. Exercise the same authenticated-origin cancellation path
// as the launcher, with one real engine, after it becomes ready for inference.
func TestProbeCancelLive(t *testing.T) {
	id, dir := os.Getenv("CHATAI_CANCEL_MODEL"), os.Getenv("CHATAI_CHECK_ROOT")
	if (id != "mini" && id != "pro") || !filepath.IsAbs(dir) {
		t.Skip("select a local real model explicitly")
	}
	previous := root
	root = dir
	defer func() { root = previous }()
	a := &app{}
	defer a.stop()
	req, _ := json.Marshal(map[string]string{"ID": id})
	if resp := checkHTTP(a, "/api/check", string(req)); resp.Code != 200 {
		t.Fatal(resp.Body.String())
	}
	job := a.probe
	poll := time.NewTicker(10 * time.Millisecond)
	defer poll.Stop()
	var requested time.Time
	for {
		select {
		case <-job.done:
			r := job.snapshot()
			if requested.IsZero() || r.Phase != "cancelled" || len(r.Rows) != 1 || !r.Rows[0].Released || r.Rows[0].Phase != "cancelled" || r.Rows[0].Device == "" {
				t.Fatalf("cancel failed %s %+v", r.Phase, r.Rows)
			}
			t.Logf("Model=%s Device=%s Phase=%s Released=%v Engine exit after cancel=%v", id, r.Rows[0].Device, r.Phase, r.Rows[0].Released, time.Since(requested).Round(time.Millisecond))
			if smiPath() != "" {
				after := newCardSampler()
				after.sample(t.Context(), "before")
				for _, gpu := range after.summary() {
					if gpu.BeforeMiB != nil {
						t.Logf("After stop: %s used %d MiB (whole device)", gpu.Name, *gpu.BeforeMiB)
					}
				}
			}
			return
		case <-poll.C:
			if !requested.IsZero() {
				continue
			}
			r := job.snapshot()
			if r.Rows[0].Phase != "measuring" {
				continue
			}
			data, _ := json.Marshal(map[string]string{"RunID": r.RunID})
			requested = time.Now()
			if resp := checkHTTP(a, "/api/check/cancel", string(data)); resp.Code != 200 {
				t.Fatalf("cancel HTTP %d", resp.Code)
			}
		}
	}
}
