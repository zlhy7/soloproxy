//go:build darwin

package scanner

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/zlhy7/soloproxy/internal/preset"
)

// ScanPresets scans /Applications and ~/Applications on macOS for built-in presets.
func ScanPresets() []PresetScanItem {
	home, _ := os.UserHomeDir()
	searchDirs := []string{"/Applications", filepath.Join(home, "Applications")}

	presets := preset.BuiltinPresets()
	items := make([]PresetScanItem, 0, len(presets))
	for _, p := range presets {
		item := PresetScanItem{Preset: p}
		for _, dir := range searchDirs {
			for _, appName := range p.MacAppNames {
				candidate := filepath.Join(dir, appName)
				if info, err := os.Stat(candidate); err == nil && info.IsDir() {
					item.Detected = true
					item.DetectedPath = candidate
					break
				}
			}
			if item.Detected {
				break
			}
		}
		items = append(items, item)
	}
	return items
}

// ListRunningProcesses returns currently running .app processes on macOS.
func ListRunningProcesses() ([]RunningProcess, error) {
	out, err := exec.Command("ps", "-axo", "pid=,comm=").Output()
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(out), "\n")
	seen := map[string]bool{}
	var res []RunningProcess
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if !strings.Contains(line, ".app/Contents/MacOS/") {
			continue
		}
		fields := strings.SplitN(line, " ", 2)
		if len(fields) != 2 {
			continue
		}
		pid, _ := strconv.Atoi(strings.TrimSpace(fields[0]))
		binPath := strings.TrimSpace(fields[1])
		idx := strings.Index(binPath, ".app/")
		if idx < 0 {
			continue
		}
		appPath := binPath[:idx+4]
		if seen[appPath] {
			continue
		}
		seen[appPath] = true
		name := strings.TrimSuffix(filepath.Base(appPath), ".app")
		res = append(res, RunningProcess{PID: pid, Name: name, Path: appPath})
	}
	return res, nil
}
