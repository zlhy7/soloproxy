package launcher

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/zlhy7/soloproxy/internal/config"
)

func cursorSettingsPath() (string, error) {
	if runtime.GOOS == "windows" {
		appData := os.Getenv("APPDATA")
		if appData == "" {
			return "", fmt.Errorf("APPDATA 环境变量为空")
		}
		return filepath.Join(appData, "Cursor", "User", "settings.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "Application Support", "Cursor", "User", "settings.json"), nil
}

// SyncCursorSettings backs up Cursor's settings.json and writes http.proxy + http.proxySupport=override.
func SyncCursorSettings(store *config.Store, proxyURL string) (string, error) {
	target, err := cursorSettingsPath()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return "", err
	}

	var backupPath string
	data := map[string]any{}
	if raw, err := os.ReadFile(target); err == nil && len(raw) > 0 {
		backupName := fmt.Sprintf("cursor-settings-%s.json.bak", time.Now().Format("20060102-150405"))
		backupPath = filepath.Join(store.BackupsDir(), backupName)
		_ = os.WriteFile(backupPath, raw, 0o644)
		_ = json.Unmarshal(raw, &data)
	}

	data["http.proxy"] = proxyURL
	data["http.proxySupport"] = "override"

	out, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return backupPath, err
	}
	if err := os.WriteFile(target, out, 0o644); err != nil {
		return backupPath, err
	}
	return backupPath, nil
}

// RestoreCursorSettings restores Cursor's settings.json from backup if available.
func RestoreCursorSettings(backupPath string) error {
	if backupPath == "" {
		return nil
	}
	raw, err := os.ReadFile(backupPath)
	if err != nil {
		return err
	}
	target, err := cursorSettingsPath()
	if err != nil {
		return err
	}
	return os.WriteFile(target, raw, 0o644)
}

func sanitizeFileName(name string) string {
	replacer := strings.NewReplacer(
		"/", "-", "\\", "-", ":", "-", "*", "-",
		"?", "", "\"", "", "<", "", ">", "", "|", "-",
	)
	out := strings.TrimSpace(replacer.Replace(name))
	if out == "" {
		return "App（走代理）"
	}
	return out
}

func bypassListFromNoProxy(noProxy string) string {
	parts := strings.Split(noProxy, ",")
	cleaned := make([]string, 0, len(parts)+1)
	cleaned = append(cleaned, "<local>")
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" || p == "localhost" || p == "::1" {
			continue
		}
		cleaned = append(cleaned, p)
	}
	return strings.Join(cleaned, ";")
}
