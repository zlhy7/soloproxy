package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

const AppDirName = ".soloproxy"

// GlobalConfig stores user-level proxy settings and bypass rules.
type GlobalConfig struct {
	ProxyURL        string   `json:"proxyUrl"`
	NoProxy         string   `json:"noProxy"`
	VerifyPortOwner bool     `json:"verifyPortOwner"`
	AllowedOwners   []string `json:"allowedOwners"`
}

// ManagedEntry represents a proxy launch entry created and tracked by SoloProxy.
type ManagedEntry struct {
	ID                 string   `json:"id"`
	PresetID           string   `json:"presetId,omitempty"`
	Name               string   `json:"name"`
	Abbr               string   `json:"abbr"`
	Color              string   `json:"color"`
	TargetPath         string   `json:"targetPath"`
	MSIXPackage        string   `json:"msixPackage,omitempty"`
	MacBinaryRel       string   `json:"macBinaryRel,omitempty"`
	ProxyURL           string   `json:"proxyUrl"`
	UseCLIArgs         bool     `json:"useCliArgs"`
	UseEnvVars         bool     `json:"useEnvVars"`
	KillExisting       bool     `json:"killExisting"`
	SyncCursorSettings bool     `json:"syncCursorSettings"`
	ExtraElectronEnv   bool     `json:"extraElectronEnv"`
	TestURLs           []string `json:"testUrls"`
	LauncherPath       string   `json:"launcherPath"`
	ShortcutPath       string   `json:"shortcutPath"`
	LogPath            string   `json:"logPath"`
	SettingsBackupPath string   `json:"settingsBackupPath,omitempty"`
	CreatedAt          string   `json:"createdAt"`
}

// Store manages persistence under ~/.soloproxy/.
type Store struct {
	mu      sync.Mutex
	baseDir string
}

func NewStore() (*Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	base := filepath.Join(home, AppDirName)
	for _, sub := range []string{"", "launchers", "logs", "backups"} {
		if err := os.MkdirAll(filepath.Join(base, sub), 0o755); err != nil {
			return nil, err
		}
	}
	return &Store{baseDir: base}, nil
}

func (s *Store) BaseDir() string {
	return s.baseDir
}

func (s *Store) LaunchersDir() string {
	return filepath.Join(s.baseDir, "launchers")
}

func (s *Store) LogsDir() string {
	return filepath.Join(s.baseDir, "logs")
}

func (s *Store) BackupsDir() string {
	return filepath.Join(s.baseDir, "backups")
}

func DefaultGlobalConfig() GlobalConfig {
	defaultProxy := "http://127.0.0.1:10808"
	if runtime.GOOS == "darwin" {
		defaultProxy = "http://127.0.0.1:1087"
	}
	return GlobalConfig{
		ProxyURL:        defaultProxy,
		NoProxy:         "localhost,127.0.0.1,::1,127.0.0.0/8,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16,169.254.0.0/16,*.local,*.corp,*.internal",
		VerifyPortOwner: true,
		AllowedOwners:   []string{"xray", "v2rayn", "v2rayu", "clash", "mihomo", "sing-box", "verge", "nekoray"},
	}
}

func (s *Store) LoadConfig() (GlobalConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	p := filepath.Join(s.baseDir, "config.json")
	data, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		cfg := DefaultGlobalConfig()
		_ = s.saveJSONLocked(p, cfg)
		return cfg, nil
	}
	if err != nil {
		return DefaultGlobalConfig(), err
	}
	var cfg GlobalConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return DefaultGlobalConfig(), err
	}
	if cfg.ProxyURL == "" {
		cfg.ProxyURL = DefaultGlobalConfig().ProxyURL
	}
	if cfg.NoProxy == "" {
		cfg.NoProxy = DefaultGlobalConfig().NoProxy
	}
	if len(cfg.AllowedOwners) == 0 {
		cfg.AllowedOwners = DefaultGlobalConfig().AllowedOwners
	}
	return cfg, nil
}

func (s *Store) SaveConfig(cfg GlobalConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveJSONLocked(filepath.Join(s.baseDir, "config.json"), cfg)
}

func (s *Store) LoadEntries() ([]ManagedEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	p := filepath.Join(s.baseDir, "registry.json")
	data, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return []ManagedEntry{}, nil
	}
	if err != nil {
		return nil, err
	}
	var entries []ManagedEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return []ManagedEntry{}, err
	}
	return entries, nil
}

func (s *Store) SaveEntries(entries []ManagedEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveJSONLocked(filepath.Join(s.baseDir, "registry.json"), entries)
}

func (s *Store) saveJSONLocked(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
