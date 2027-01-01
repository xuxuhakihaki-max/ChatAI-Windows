package main

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type shortcut struct{ name, path string }

func programRoots() []string {
	var roots []string
	for _, env := range []string{"APPDATA", "ProgramData"} {
		base := os.Getenv(env)
		if filepath.IsAbs(base) && !strings.HasPrefix(base, "\\\\") {
			roots = append(roots, filepath.Join(base, "Microsoft", "Windows", "Start Menu", "Programs"))
		}
	}
	return roots
}
func blockedProgram(s string) bool {
	k := folded(s)
	switch k {
	case "cmd", "command prompt", "powershell", "pwsh", "powershell_ise", "terminal", "windowsterminal", "wt", "wscript", "cscript", "rundll32", "regsvr32", "mshta", "msiexec", "regedit", "reg", "schtasks", "taskkill", "shutdown", "logoff", "format", "diskpart", "bcdedit", "conhost", "dllhost", "mmc", "control", "control panel", "computer management", "explorer", "file explorer", "taskmgr", "task manager", "system", "system settings", "systemsettings", "winlogon", "wininit", "wmic", "services", "svchost", "dwm", "lsass", "csrss", "smss", "sihost", "fontdrvhost", "shellexperiencehost", "startmenuexperiencehost", "runtimebroker", "searchhost", "securityhealthsystray", "taskhostw", "applicationframehost", "chatai", "chat ai", "llama-server", "whisper-cli", "python", "pythonw", "wsl", "bash", "sh", "node", "java", "javaw", "psexec", "runas", "install", "repair", "setup", "update", "restart", "remove", "reset", "help", "readme":
		return true
	}
	for _, s := range []string{"uninstall", "unins0", "go cai dat", "go bo", "winpowershell", "windows powershell", "windows terminal", "as administrator", "administrative tools", "windows tools", "windows system", "windows security", "command prompt", "registry editor", "shutdown", "khoi dong lai", "system32", "syswow64"} {
		if strings.Contains(k, s) {
			return true
		}
	}
	return false
}
func scanShortcuts(ctx context.Context, roots []string) []shortcut {
	var links []shortcut
	for _, dir := range roots {
		if !filepath.IsAbs(dir) {
			continue
		}
		_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if ctx.Err() != nil || len(links) >= 12000 {
				return fs.SkipAll
			}
			if err != nil || d.Type()&fs.ModeSymlink != 0 {
				return nil
			}
			if d.IsDir() {
				if path != dir && blockedProgram(d.Name()) {
					return fs.SkipDir
				}
				return nil
			}
			ext := filepath.Ext(path)
			if !d.Type().IsRegular() || !strings.EqualFold(ext, ".lnk") {
				return nil
			}
			name := strings.TrimSuffix(d.Name(), ext)
			if blockedProgram(name) {
				return nil
			}
			links = append(links, shortcut{name, path})
			return nil
		})
	}
	return links
}
func matchShortcut(name string, links []shortcut) (shortcut, bool) {
	// The second result means ambiguous. Never select by arbitrary substring.
	needle := keyName(name)
	if blockedProgram(name) || needle == "" {
		return shortcut{}, false
	}
	best := 0
	var chosen shortcut
	multiple := false
	for _, link := range links {
		k := keyName(link.name)
		score := 0
		switch {
		case folded(name) == folded(link.name):
			score = 4
		case needle == k:
			score = 3
		case strings.ReplaceAll(k, " ", "") == strings.ReplaceAll(needle, " ", ""):
			score = 2
		case siteBook[needle] == "" && len(needle) >= 4 && (strings.HasPrefix(k, needle+" ") || strings.HasSuffix(k, " "+needle)):
			score = 1
		}
		if score > best {
			best, chosen, multiple = score, link, false
		} else if score > 0 && score == best && folded(chosen.name) != folded(link.name) {
			multiple = true
		}
	}
	if multiple {
		return shortcut{}, true
	}
	return chosen, false
}

type desktopWindow struct {
	handle             uintptr
	pid                uint32
	path, title, class string
}

func imageName(path string) string {
	base := filepath.Base(path)
	return strings.ToLower(strings.TrimSuffix(base, filepath.Ext(base)))
}
func (w desktopWindow) browser() bool {
	switch imageName(w.path) {
	case "firefox", "waterfox", "librewolf", "floorp":
		return w.class == "MozillaWindowClass"
	case "chrome", "msedge", "brave", "opera", "vivaldi", "browser", "coccoc", "chromium", "arc":
		return w.class == "Chrome_WidgetWin_1"
	}
	return false
}
func (w desktopWindow) chatTab() bool {
	return protectedPage(w.title)
}
func windowKey(path string) string {
	k := imageName(path)
	switch k {
	case "code":
		return "visual studio code"
	case "browser":
		if strings.Contains(strings.ToLower(path), "coccoc") {
			return "coc coc"
		}
	}
	return keyName(k)
}
func sameWindow(a, b desktopWindow) bool {
	return a.handle != 0 && a.handle == b.handle && a.pid != 0 && a.pid == b.pid && a.path != "" && strings.EqualFold(a.path, b.path)
}
func inDirectory(path, dir string) bool {
	if dir == "" || !filepath.IsAbs(dir) {
		return false
	}
	rel, err := filepath.Rel(strings.ToLower(dir), strings.ToLower(path))
	return err == nil && filepath.IsLocal(rel)
}
func (w desktopWindow) safeApp() bool {
	if w.pid <= 4 || w.handle == 0 || !filepath.IsAbs(w.path) || !strings.EqualFold(filepath.Ext(w.path), ".exe") || blockedProgram(imageName(w.path)) {
		return false
	}
	return regularAppPath(w.path)
}
func regularAppPath(path string) bool {
	switch imageName(path) {
	case "notepad", "mspaint", "calc", "calculatorapp", "snippingtool", "wordpad":
		return true
	}
	return !inDirectory(path, os.Getenv("SystemRoot")) && !inDirectory(path, os.Getenv("WINDIR"))
}
func targetWindow(windows []desktopWindow, name, path string, tab bool) (desktopWindow, bool) {
	var first desktopWindow
	for _, w := range windows {
		if !w.safeApp() || w.chatTab() {
			continue
		}
		if tab {
			if w.browser() {
				return w, true
			}
			continue
		}
		if path != "" {
			if !strings.EqualFold(path, w.path) {
				continue
			}
		} else if windowKey(w.path) != keyName(name) {
			continue
		}
		if first.handle != 0 && !strings.EqualFold(first.path, w.path) {
			return desktopWindow{}, false
		}
		if first.handle == 0 {
			first = w
		}
	}
	return first, first.handle != 0
}
