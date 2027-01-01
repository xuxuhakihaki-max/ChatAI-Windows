package main

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

func safePowerShell(ctx context.Context, script string, args []string, limit time.Duration) ([]byte, error) {
	path := installed("SystemRoot", "System32\\WindowsPowerShell\\v1.0\\powershell.exe")
	if path == "" {
		return nil, errors.New("Không tìm thấy Windows PowerShell.")
	}
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	// No interpolation of arguments, model output, OCR text, or clipboard.
	code := "$ErrorActionPreference = 'Stop'\n[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)\n" + script
	data, _ := binary.Append(nil, binary.LittleEndian, utf16.Encode([]rune(code)))
	cmd := exec.CommandContext(ctx, path, "-NoLogo", "-NonInteractive", "-NoProfile", "-EncodedCommand", base64.StdEncoding.EncodeToString(data))
	cmd.Dir = filepath.Dir(path)
	cmd.Env = os.Environ()
	if len(args) == 1 {
		cmd.Env = append(cmd.Env, "CHATAI_AGENT_ARG="+args[0])
	}
	options(cmd)
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("PowerShell: %w", ctx.Err())
		}
		return nil, desktopFailure("PowerShell", err)
	}
	if len(out) > 64<<10 {
		return nil, errors.New("PowerShell trả quá 64 KiB dữ liệu.")
	}
	return out, nil
}

const recycleScript = `
Add-Type -AssemblyName Microsoft.VisualBasic
$docs=[Environment]::GetFolderPath('MyDocuments')
if (!$docs -or $docs.StartsWith('\\') -or [IO.Path]::GetFileName($env:CHATAI_AGENT_ARG) -cne $env:CHATAI_AGENT_ARG) {throw 'Path'}
$path=[IO.Path]::Combine($docs,$env:CHATAI_AGENT_ARG)
$item=Get-Item -LiteralPath $path -Force
if ($item.FullName -ne $path -or ($item.Attributes -band ([IO.FileAttributes]::ReparsePoint -bor [IO.FileAttributes]::System -bor [IO.FileAttributes]::Hidden))) {throw 'Attribute'}
if ((Get-Item -LiteralPath $docs).Attributes -band [IO.FileAttributes]::ReparsePoint) {throw 'Folder'}
if ($item.PSIsContainer) {
 if (Get-ChildItem -LiteralPath $path -Force | Select-Object -First 1) {throw 'Not empty'}
 [Microsoft.VisualBasic.FileIO.FileSystem]::DeleteDirectory($path,'OnlyErrorDialogs','SendToRecycleBin','ThrowException')
} else {
 [Microsoft.VisualBasic.FileIO.FileSystem]::DeleteFile($path,'OnlyErrorDialogs','SendToRecycleBin','ThrowException')
}
if (Test-Path -LiteralPath $path) {throw 'Still exists'}
'Đã chuyển vào Thùng rác.'
`

// Elevation describes this process, not its ability to use a specific window.
// Query only for diagnostics. Neither a standard nor an elevated token grants
// extra actions or replaces the existing command and confirmation checks.
func windowsElevation() (bool, error) {
	token, err := syscall.OpenCurrentProcessToken()
	if err != nil {
		return false, fmt.Errorf("OpenProcessToken(TOKEN_QUERY): %s", winErrorDetail(err))
	}
	defer token.Close()
	return readWindowsElevation(func(level, returned *uint32) error {
		return syscall.GetTokenInformation(token, syscall.TokenElevation, (*byte)(unsafe.Pointer(level)), uint32(unsafe.Sizeof(*level)), returned)
	})
}

func desktopFailure(operation string, cause error) error {
	elevated, err := windowsElevation()
	return describeWindowsFailure(operation, cause, elevated, err)
}

func runAgentShell(ctx context.Context, a agentAction) (string, error) {
	if _, err := a.policy(screen{}); err != nil || a.Tool != "system_shell" {
		return "", errors.New("Lệnh bị chặn.")
	}
	var out []byte
	var err error
	switch a.Action {
	case "cmd_version", "shutdown", "restart":
		path, args := installed("SystemRoot", "System32\\cmd.exe"), []string{"/d", "/c", "ver"}
		if a.Action != "cmd_version" {
			path = installed("SystemRoot", "System32\\shutdown.exe")
			args = []string{map[string]string{"shutdown": "/s", "restart": "/r"}[a.Action], "/t", "0"}
		}
		short, cancel := context.WithTimeout(ctx, 4*time.Second)
		defer cancel()
		if path == "" {
			return "", errors.New("Thiếu công cụ Windows.")
		}
		cmd := exec.CommandContext(short, path, args...)
		cmd.Dir = filepath.Dir(path)
		options(cmd)
		out, err = cmd.Output()
		if err != nil {
			if short.Err() != nil {
				return "", short.Err()
			}
			return "", desktopFailure(filepath.Base(path), err)
		}
		if a.Action != "cmd_version" {
			return "Đã gửi yêu cầu nguồn điện cho Windows.", nil
		}
	case "recycle":
		out, err = safePowerShell(ctx, recycleScript, []string{a.Target}, 10*time.Second)
	default:
		code := map[string]string{
			"ps_date":   "Get-Date -Format 'yyyy-MM-dd HH:mm:ss K'",
			"ps_uptime": "(Get-Date) - (Get-CimInstance Win32_OperatingSystem).LastBootUpTime | Select-Object Days,Hours,Minutes | ConvertTo-Json -Compress",
			"ps_disk":   "[IO.DriveInfo]::GetDrives() | Where-Object { $_.DriveType -eq 'Fixed' -and $_.IsReady } | Select-Object Name,AvailableFreeSpace,TotalSize | ConvertTo-Json -Compress",
		}[a.Action]
		if code == "" {
			return "", errors.New("Chỉ chạy mẫu lệnh cục bộ đã duyệt.")
		}
		out, err = safePowerShell(ctx, code, nil, 6*time.Second)
	}
	if err != nil {
		return "", err
	}
	return clipAgent(strings.TrimSpace(string(out)), 800), nil
}
func restoreTarget(ctx context.Context, s screen) error {
	current := inspectWindow(active())
	if current.handle != s.win.handle {
		// After manual approval only switch back from ChatAI, never steal an
		// unrelated window. This also handles a phone-initiated operation.
		if !current.chatTab() || !bringForward(ctx, s.win) {
			return errFocus
		}
	}
	now := inspectWindow(active())
	if ctx.Err() != nil || !sameWindow(s.win, now) || now.title != s.win.title || now.class != s.win.class || !now.safeApp() || now.chatTab() {
		return errFocus
	}
	return nil
}
func agentWindow(ctx context.Context, a agentAction, s screen) (string, error) {
	name := alias(a.Target)
	switch a.Action {
	case "new_tab", "next_tab", "previous_tab":
		if !s.win.browser() || restoreTarget(ctx, s) != nil {
			return "", errFocus
		}
		keys := map[string][]uint16{"new_tab": {17, 84}, "next_tab": {17, 9}, "previous_tab": {17, 16, 9}}[a.Action]
		if err := sendChord(ctx, s, keys); err != nil {
			return "", err
		}
		return "Đã gửi phím chuyển thẻ.", nil
	case "open", "close", "close_tab":
		q, ok := parseQuick(map[bool]string{true: "đóng ", false: "mở "}[a.Action == "close"] + name)
		if a.Action == "close_tab" {
			q, ok = parseQuick("đóng tab")
		}
		if !ok {
			return "", errors.New("Tên đích không hợp lệ.")
		}
		quickGate.Lock()
		if quickGate.busy {
			quickGate.Unlock()
			return "", errors.New("Đang có lệnh Windows khác.")
		}
		quickGate.busy = true
		quickGate.Unlock()
		defer func() { quickGate.Lock(); quickGate.busy = false; quickGate.Unlock() }()
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if a.Action == "open" && (name == "Visual Studio Code" || name == "Notepad") {
			path := installed("SystemRoot", "System32\\notepad.exe")
			if name == "Visual Studio Code" {
				path = installed("LOCALAPPDATA", "Programs\\Microsoft VS Code\\Code.exe")
				if path == "" {
					path = installed("ProgramFiles", "Microsoft VS Code\\Code.exe")
				}
			}
			if path != "" {
				before := windowsNow()
				if ctx.Err() != nil {
					return "", ctx.Err()
				}
				if err := startKnown(path); err != nil {
					return "", fmt.Errorf("Không mở được %s. %w", name, err)
				}
				focusAfter(ctx, before, path, name, false)
				return "Đã yêu cầu mở " + name + ".", nil
			}
		}
		msg := launchQuick(ctx, q)
		if !strings.HasPrefix(msg, "Đã ") && !strings.Contains(msg, ". Đã mở ") {
			return "", errors.New(msg)
		}
		return msg, nil
	case "minimize", "maximize", "restore", "switch":
		w, ok := targetWindow(windowsNow(), name, "", false)
		if !ok || ctx.Err() != nil {
			return "", errors.New("Không tìm thấy cửa sổ đích duy nhất.")
		}
		if a.Action != "minimize" && !bringForward(ctx, w) {
			return "", errFocus
		}
		if a.Action != "switch" {
			if ctx.Err() != nil || !sameWindow(w, inspectWindow(w.handle)) {
				return "", errFocus
			}
			restoreWindow.Call(w.handle, map[string]uintptr{"minimize": 6, "maximize": 3, "restore": 9}[a.Action])
		}
		return fmt.Sprintf("Đã yêu cầu %s · %s", a.Action, name), nil
	}
	return "", errors.New("Thao tác cửa sổ không hợp lệ.")
}
func (nativeDesktop) Execute(ctx context.Context, a agentAction, s screen) (string, error) {
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if _, err := a.policy(s); err != nil {
		return "", err
	}
	switch a.Tool {
	case "window_system":
		return agentWindow(ctx, a, s)
	case "system_shell":
		return runAgentShell(ctx, a)
	case "input_control":
		return agentInput(ctx, a, s)
	}
	return "", errors.New("Công cụ không hợp lệ.")
}
