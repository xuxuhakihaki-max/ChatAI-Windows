package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image/jpeg"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// The planner can only propose typed operations. It cannot set approval,
// provide a script, select the model, or change the task's authority.
var agentKeys = map[string][]uint16{
	"ctrl+a": {17, 65}, "ctrl+c": {17, 67}, "ctrl+f": {17, 70}, "ctrl+l": {17, 76}, "ctrl+s": {17, 83}, "ctrl+z": {17, 90},
	"enter": {13}, "tab": {9}, "shift+tab": {16, 9}, "down": {40}, "up": {38}, "left": {37}, "right": {39}, "space": {32},
	"home": {36}, "end": {35}, "pagedown": {34}, "pageup": {33}, "backspace": {8}, "delete": {46},
}

func needsClipboard(s string) bool {
	return utf8.RuneCountInString(s) > 24 || strings.ContainsFunc(s, func(r rune) bool { return r > 127 || r == '\n' })
}
func alias(s string) string {
	switch keyName(s) {
	case "chrome":
		return "Chrome"
	case "zalo":
		return "Zalo"
	case "code", "vscode", "vs code", "visual studio code":
		return "Visual Studio Code"
	case "edge":
		return "Edge"
	case "notepad":
		return "Notepad"
	}
	return strings.TrimSpace(s)
}

// Do not allow text direction overrides to disguise a filename or approval.
func misleadingControl(r rune) bool { return unicode.Is(unicode.Bidi_Control, r) }
func safeLeaf(s string) bool {
	if s == "" || len(s) > 160 || strings.ContainsAny(s, "<>:\"/\\|?*") || strings.HasPrefix(s, ".") || strings.Trim(s, " .") != s || strings.ContainsFunc(s, unicode.IsControl) {
		return false
	}
	k := strings.ToLower(strings.Split(s, ".")[0])
	return k != "nul" && k != "prn" && k != "con" && k != "aux" && !strings.HasPrefix(k, "com") && !strings.HasPrefix(k, "lpt")
}
func (a agentAction) policy(s screen) (string, error) {
	bad := errors.New("Thao tác nằm ngoài phạm vi cho phép hoặc thiếu đích rõ ràng.")
	if strings.ContainsFunc(a.Target, misleadingControl) || strings.ContainsFunc(a.Text, misleadingControl) || len(a.Target) > 256 || strings.ContainsFunc(a.Target, unicode.IsControl) || len(a.Text) > 4096 || strings.ContainsRune(a.Text, 0) {
		return "", bad
	}
	if (a.Tool != "input_control" || a.Action != "type") && a.Text != "" {
		return "", bad
	}
	if (a.Tool != "input_control" || (a.Action != "move" && a.Action != "click")) && (a.X != nil || a.Y != nil) {
		return "", bad
	}
	switch a.Tool {
	case "ui_inspect":
		if (a.Action == "inspect" || a.Action == "vision") && a.Target == "" {
			return "", nil
		}
	case "system_shell":
		switch a.Action {
		case "cmd_version", "ps_date", "ps_disk", "ps_uptime":
			if a.Target == "" {
				return "", nil
			}
		case "shutdown", "restart":
			if a.Target == "" {
				return map[string]string{"shutdown": "Tắt máy ngay", "restart": "Khởi động lại máy ngay"}[a.Action] + ". Có thể mất dữ liệu chưa lưu.", nil
			}
		case "recycle":
			if safeLeaf(a.Target) {
				return "Chuyển một tệp hoặc thư mục trống trong Documents vào Thùng rác.\n" + a.Target, nil
			}
		}
	case "window_system":
		switch a.Action {
		case "open", "close", "switch", "minimize", "maximize", "restore":
			name := alias(a.Target)
			if name == "" || blockedProgram(name) {
				return "", bad
			}
			q, ok := parseQuick("mở " + name)
			if !ok || q.app == "play" || q.app == "link" || q.app == "site" && namedWebsite(name) == "" {
				return "", bad
			}
			if a.Action == "open" {
				switch name {
				case "Chrome", "Zalo", "Visual Studio Code", "Notepad", "Edge":
					return "", nil
				}
				return "Mở ứng dụng hoặc trang HTTPS · " + name, nil
			}
			if a.Action == "close" {
				return "Đóng cửa sổ · " + name + ". Các tab và tài liệu chưa lưu có thể bị ảnh hưởng.", nil
			}
			return "", nil
		case "next_tab", "previous_tab", "new_tab", "close_tab":
			if a.Target != "" {
				return "", bad
			}
			if a.Action == "close_tab" {
				return "Đóng tab trình duyệt theo quy tắc tab đã ghi nhớ của ChatAI.", nil
			}
			if !s.win.browser() || s.win.chatTab() {
				return "", errors.New("Cần chuyển đến cửa sổ trình duyệt đích trước.")
			}
			return "", nil
		}
	case "input_control":
		if s.accessErr != nil {
			return "", s.accessErr
		}
		if s.win.handle == 0 || s.win.chatTab() || s.Password || s.W == 0 || s.H == 0 {
			return "", errors.New("Chưa xác minh được cửa sổ hoặc đang ở ô mật khẩu.")
		}
		dest := clipAgent(s.Title, 150) + "\n" + clipAgent(s.Focus, 100)
		switch a.Action {
		case "move", "click":
			if a.Target == "" || a.X == nil || a.Y == nil || *a.X < 0 || *a.X >= s.W || *a.Y < 0 || *a.Y >= s.H {
				return "", bad
			}
			if a.Action == "move" {
				return "", nil
			}
			return fmt.Sprintf("Nhấp chuột tại (%d, %d) trên ảnh %d × %d · %s\n%s\nCó thể gửi tin, đặt hàng hoặc thay đổi dữ liệu.", *a.X, *a.Y, s.W, s.H, a.Target, dest), nil
		case "scroll":
			if a.Target == "up" || a.Target == "down" {
				return "", nil
			}
		case "hotkey":
			if len(agentKeys[a.Target]) != 0 {
				return "Gửi phím " + a.Target + " · " + dest + "\nCó thể kích hoạt nút, gửi nội dung hoặc thay đổi dữ liệu.", nil
			}
		case "type":
			if strings.TrimSpace(a.Text) != "" && !strings.ContainsFunc(a.Text, func(r rune) bool { return unicode.IsControl(r) && r != '\n' && r != '\r' }) {
				return "Nhập văn bản · " + dest + "\nKiểm tra đúng nơi nhận và nội dung. Một số ứng dụng có thể gửi ngay.\n" + a.Text, nil
			}
		}
	}
	return "", bad
}

// Ignore isolated blinking pixels when deciding whether a screen changed.
func changed(a, b screen) bool {
	if a.focusID != b.focusID || a.win.handle != b.win.handle || a.win.pid != b.win.pid || a.Title != b.Title || a.Focus != b.Focus || a.W != b.W || a.H != b.H || a.Left != b.Left || a.Top != b.Top || a.Width != b.Width || a.Height != b.Height {
		return true
	}
	if bytes.Equal(a.JPEG, b.JPEG) {
		return false
	}
	x, e := jpeg.Decode(bytes.NewReader(a.JPEG))
	y, f := jpeg.Decode(bytes.NewReader(b.JPEG))
	if e != nil || f != nil || x.Bounds() != y.Bounds() {
		return true
	}
	n := 0
	for p := 0; p < x.Bounds().Dy(); p += 2 {
		for q := 0; q < x.Bounds().Dx(); q += 2 {
			r, g, h, _ := x.At(q, p).RGBA()
			u, v, w, _ := y.At(q, p).RGBA()
			if absColor(r, u)+absColor(g, v)+absColor(h, w) > 17000 {
				n++
				if n > 18 {
					return true
				}
			}
		}
	}
	return false
}
func absColor(a, b uint32) uint32 {
	if a > b {
		return a - b
	}
	return b - a
}

func (j *agentJob) observe(step int, before *screen) (screen, error) {
	var err error
	for i := 0; i <= agentRetries; i++ {
		if before != nil || i > 0 {
			j.phase("Đang kiểm tra màn hình")
			if !waitDesktop(j.ctx, j.c.wait*time.Duration(1<<i)) {
				return screen{}, j.ctx.Err()
			}
		}
		if j.ctx.Err() != nil {
			return screen{}, j.ctx.Err()
		}
		var s screen
		s, err = j.c.desktop.Inspect(j.ctx)
		if err == nil && (before == nil || changed(*before, s)) {
			return s, nil
		}
		if err == nil {
			err = errors.New("Màn hình không thay đổi. Không lặp thao tác để tránh nhấn hoặc gửi hai lần.")
		}
		j.log(step, agentAction{Tool: "ui_inspect", Action: fmt.Sprintf("kiểm tra %d/3", i+1)}, err.Error(), false)
	}
	return screen{}, err
}

func (j *agentJob) loop() (string, error) {
	var s screen
	var history, previous string
	var identical int
	for step := 1; step <= agentSteps; step++ {
		var a agentAction
		var err error
		j.phase(fmt.Sprintf("Bước %d/%d · Đang chọn thao tác", step, agentSteps))
		for retry := 0; retry <= agentRetries; retry++ {
			if j.ctx.Err() != nil {
				return "", j.ctx.Err()
			}
			a, err = j.c.brain.Next(j.ctx, j.model, j.goal, history, s)
			if err == nil {
				break
			}
			j.log(step, agentAction{Tool: "Ollama", Action: "lập kế hoạch"}, err.Error(), false)
			if !waitDesktop(j.ctx, j.c.wait) {
				return "", j.ctx.Err()
			}
		}
		if err != nil {
			return "", err
		}
		if j.ctx.Err() != nil {
			return "", j.ctx.Err()
		}
		if a.Tool == "finish" && strings.TrimSpace(a.Text) != "" {
			if step == 1 {
				return "", errors.New("Chưa có kết quả từ công cụ. Hãy nêu rõ thao tác cần làm.")
			}
			return clipAgent(a.Text, 1600), nil
		}
		if a.Tool == "stop" {
			return "", errors.New(clipAgent(a.Text, 300))
		}
		signature, _ := json.Marshal(a)
		if string(signature) == previous {
			identical++
		} else {
			identical = 0
		}
		previous = string(signature)
		if identical >= 2 || identical > 0 && (a.Tool == "input_control" && a.Action != "scroll" || a.Tool == "system_shell" || a.Action == "open" || a.Action == "close_tab" || a.Action == "close") {
			err = errors.New("Phát hiện lặp thao tác. Đã chặn bước tiếp theo.")
			j.log(step, a, err.Error(), false)
			return "", err
		}
		if a.Tool == "window_system" && s.win.handle == 0 {
			// Open by alias without relying on OCR. Obtain a baseline solely for
			// the postcondition, never use it as a new instruction.
			s, err = j.observe(step, nil)
			if err != nil {
				return "", err
			}
		}
		detail, err := a.policy(s)
		if err != nil {
			j.log(step, a, err.Error(), false)
			return "", err
		}
		if detail != "" {
			if err = j.confirm(detail, a, s); err != nil {
				j.log(step, a, err.Error(), false)
				return "", err
			}
		}
		if j.ctx.Err() != nil {
			return "", j.ctx.Err()
		}
		j.phase(fmt.Sprintf("Bước %d/%d · %s", step, agentSteps, a.Tool))
		result := ""
		if a.Tool == "ui_inspect" {
			s, err = j.observe(step, nil)
			result = "Đã đọc cửa sổ · " + s.Title
		} else {
			// Do not retry a non-idempotent action after dispatch. Only the
			// observation and safe, read-only queries are eligible for retry.
			for i := 0; i <= agentRetries; i++ {
				if j.ctx.Err() != nil {
					return "", j.ctx.Err()
				}
				result, err = j.c.desktop.Execute(j.ctx, a, s)
				if err == nil || a.Tool != "system_shell" || detail != "" || i == agentRetries {
					break
				}
				j.log(step, a, err.Error(), false)
				if !waitDesktop(j.ctx, j.c.wait) {
					return "", j.ctx.Err()
				}
			}
			if err == nil && a.Tool != "system_shell" && a.Action != "move" && !(a.Action == "hotkey" && a.Target == "ctrl+c") {
				s, err = j.observe(step, &s)
			}
		}
		if err != nil {
			j.log(step, a, err.Error(), false)
			return "", err
		}
		j.log(step, a, result, true)
		history += fmt.Sprintf("%d. %s %s %s → %s\n", step, a.Tool, a.Action, clipAgent(a.Target, 64), clipAgent(result, 220))
		if r := []rune(history); len(r) > 1200 {
			history = string(r[len(r)-1200:])
		}
		if a.Tool == "system_shell" && (a.Action == "shutdown" || a.Action == "restart") {
			return result, nil
		}
		if a.Tool == "ui_inspect" && a.Action == "vision" {
			s.Tree = ""
		}
	}
	return "", fmt.Errorf("Đã đạt giới hạn %d bước. Hãy chia nhỏ yêu cầu.", agentSteps)
}
