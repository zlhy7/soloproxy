//go:build windows

package scanner

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/zlhy7/soloproxy/internal/preset"
)

func expandWinEnv(raw string) string {
	replacements := map[string]string{
		"%LOCALAPPDATA%": os.Getenv("LOCALAPPDATA"),
		"%APPDATA%":      os.Getenv("APPDATA"),
		"%ProgramFiles%": os.Getenv("ProgramFiles"),
		"%USERPROFILE%":  os.Getenv("USERPROFILE"),
	}
	out := raw
	for k, v := range replacements {
		if v != "" {
			out = strings.ReplaceAll(out, k, v)
		}
	}
	return out
}

func runHiddenPowerShell(script string) (string, error) {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

func resolveMSIXExe(pkgName, relExe string) (string, string) {
	if pkgName == "" {
		return "", ""
	}
	ps := `$p = Get-AppxPackage -Name '*` + pkgName + `*' | Select-Object -First 1; if ($p) { Write-Output ($p.PackageFamilyName + '|' + $p.InstallLocation) }`
	out, err := runHiddenPowerShell(ps)
	if err != nil || out == "" {
		return "", ""
	}
	parts := strings.SplitN(out, "|", 2)
	if len(parts) != 2 || parts[1] == "" {
		return "", ""
	}
	exePath := filepath.Join(parts[1], relExe)
	if _, err := os.Stat(exePath); err == nil {
		return parts[0], exePath
	}
	return parts[0], ""
}

// ScanPresets scans the local Windows machine for the 4 built-in preset apps.
func ScanPresets() []PresetScanItem {
	presets := preset.BuiltinPresets()
	items := make([]PresetScanItem, 0, len(presets))

	for _, p := range presets {
		item := PresetScanItem{Preset: p}

		// 1. Check MSIX package first (e.g., ChatGPT / OpenAI.Codex)
		if p.WinMSIXName != "" {
			family, exePath := resolveMSIXExe(p.WinMSIXName, p.WinMSIXRelExe)
			if exePath != "" {
				item.Detected = true
				item.DetectedPath = exePath
				item.MSIXPackage = family
				items = append(items, item)
				continue
			}
		}

		// 2. Check known install paths
		for _, candidate := range p.WinSearchPaths {
			full := expandWinEnv(candidate)
			if _, err := os.Stat(full); err == nil {
				item.Detected = true
				item.DetectedPath = full
				break
			}
		}

		// 3. Fallback: check currently running process with matching exe name
		if !item.Detected && len(p.WinExeNames) > 0 {
			procName := strings.TrimSuffix(p.WinExeNames[0], ".exe")
			ps := `(Get-Process -Name '` + procName + `' -ErrorAction SilentlyContinue | Select-Object -First 1).Path`
			if found, err := runHiddenPowerShell(ps); err == nil && found != "" {
				item.Detected = true
				item.DetectedPath = found
			}
		}

		items = append(items, item)
	}
	return items
}

// ListRunningProcesses returns unique running user processes with accessible executable paths.
func ListRunningProcesses() ([]RunningProcess, error) {
	ps := `Get-Process | Where-Object { $_.Path -and $_.MainWindowTitle -ne '' } | Select-Object Id, ProcessName, Path | ConvertTo-Json -Compress`
	out, err := runHiddenPowerShell(ps)
	if err != nil || out == "" {
		return []RunningProcess{}, err
	}
	type psProc struct {
		Id          int    `json:"Id"`
		ProcessName string `json:"ProcessName"`
		Path        string `json:"Path"`
	}
	var rawList []psProc
	if strings.HasPrefix(out, "[") {
		_ = json.Unmarshal([]byte(out), &rawList)
	} else {
		var single psProc
		if json.Unmarshal([]byte(out), &single) == nil && single.Path != "" {
			rawList = append(rawList, single)
		}
	}
	seen := map[string]bool{}
	res := make([]RunningProcess, 0, len(rawList))
	for _, r := range rawList {
		key := strings.ToLower(r.Path)
		if seen[key] {
			continue
		}
		seen[key] = true
		res = append(res, RunningProcess{PID: r.Id, Name: r.ProcessName, Path: r.Path})
	}
	return res, nil
}
