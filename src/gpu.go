package main

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// llama.cpp b13731 reports one line per device after "--list-devices".
// Only use a known backend and a numeric id. Never reuse the marketing
// name or any other part of a driver message as a command argument.
var cardLine = regexp.MustCompile("(?mi)^[ \\t]*(CUDA|Vulkan)([0-9]+):[ \\t]*([^\\r\\n]+)")

func selectDevice(list, backend string) string {
	best, priority := "", -1
	for _, row := range cardLine.FindAllStringSubmatch(list, -1) {
		if !strings.EqualFold(row[1], backend) {
			continue
		}
		name := strings.ToUpper(row[3])
		if strings.Contains(name, "LLVMPIPE") || strings.Contains(name, "SWIFTSHADER") || strings.Contains(name, "MICROSOFT BASIC RENDER") {
			continue
		}
		score := 0
		if strings.Contains(name, "NVIDIA") || strings.Contains(name, "GEFORCE") {
			score = 1
		}
		if strings.Contains(name, "RTX") {
			score = 2
		}
		if score > priority {
			best, priority = backend+row[2], score
		}
	}
	return best
}

func detectDevice(ctx context.Context, backend string) string {
	if ctx.Err() != nil {
		return ""
	}
	switch backend {
	case "CUDA":
		if runtime.GOOS != "windows" || !cudaReady(ctx) {
			return ""
		}
	case "Vulkan":
		if runtime.GOOS != "windows" || verifyEngine(ctx, true) != nil {
			return ""
		}
	default:
		return ""
	}
	probe, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	output, err := command(probe, backend, "--list-devices").CombinedOutput()
	if err != nil {
		return ""
	}
	return selectDevice(string(output), backend)
}

// The GPU libraries live outside the CPU engine directory. Do not register
// either backend globally or alter the environment of the invoking process.
func engineEnv(environ []string, dir, dev string) []string {
	env := make([]string, 0, len(environ)+2)
	cuda := strings.HasPrefix(dev, "CUDA")
	path := ""
	for _, v := range environ {
		key, val, _ := strings.Cut(v, "=")
		key = strings.ToUpper(key)
		if strings.HasPrefix(key, "LLAMA_ARG_") || strings.HasPrefix(key, "GGML_") {
			continue
		}
		if cuda && key == "PATH" {
			path = val
			continue
		}
		env = append(env, v)
	}
	if cuda {
		base := filepath.Join(dir, "cuda")
		search := base
		if path != "" {
			search += string(os.PathListSeparator) + path
		}
		env = append(env, "PATH="+search, "GGML_BACKEND_PATH="+filepath.Join(base, "ggml-cuda.dll"))
	} else if strings.HasPrefix(dev, "Vulkan") {
		env = append(env, "GGML_BACKEND_PATH="+filepath.Join(dir, "gpu", "ggml-vulkan.dll"))
	}
	return env
}

func deviceArgs(m model, dev string) []string {
	if dev == "" {
		args := []string{"--device", "none", "-ngl", "0", "--no-mmproj-offload"}
		if m.ID == "pro" || m.ID == "nova" {
			args = append(args, "--no-repack", "-fa", "on", "-ctk", "q8_0", "-ctv", "q8_0")
		}
		return args
	}
	// Keep the 12k context and one slot. Let llama.cpp estimate the number of
	// layers after other GPU applications have taken their share of VRAM.
	// The 1536 MiB target is headroom for the Windows display and work buffers,
	// not a hard limit or a guarantee from the display driver.
	return []string{"--device", dev, "-ngl", "auto", "--fit", "on", "--fit-target", "1536", "-fa", "auto"}
}

func nextDevice(ctx context.Context, previous string, detect func(context.Context, string) string) string {
	if ctx.Err() != nil {
		return ""
	}
	if previous == "" {
		if dev := detect(ctx, "CUDA"); dev != "" {
			return dev
		}
	}
	if ctx.Err() == nil && (previous == "" || strings.HasPrefix(previous, "CUDA")) {
		return detect(ctx, "Vulkan")
	}
	return ""
}
