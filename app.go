package main

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/zlhy7/soloproxy/internal/config"
	"github.com/zlhy7/soloproxy/internal/launcher"
	"github.com/zlhy7/soloproxy/internal/preset"
	"github.com/zlhy7/soloproxy/internal/scanner"
	"github.com/zlhy7/soloproxy/internal/tester"
)

type App struct {
	ctx   context.Context
	store *config.Store
}

type DashboardData struct {
	OS            string                   `json:"os"`
	Config        config.GlobalConfig      `json:"config"`
	ProxyHealth   tester.ProxyHealth       `json:"proxyHealth"`
	ScannedApps   []scanner.PresetScanItem `json:"scannedApps"`
	ManagedList   []config.ManagedEntry    `json:"managedList"`
	ConfigBaseDir string                   `json:"configBaseDir"`
}

type PickedApp struct {
	Path        string `json:"path"`
	DefaultName string `json:"defaultName"`
}

type CreateEntryRequest struct {
	PresetID           string   `json:"presetId"`
	Name               string   `json:"name"`
	TargetPath         string   `json:"targetPath"`
	MSIXPackage        string   `json:"msixPackage"`
	MacBinaryRel       string   `json:"macBinaryRel"`
	ProxyURL           string   `json:"proxyUrl"`
	UseCLIArgs         bool     `json:"useCliArgs"`
	UseEnvVars         bool     `json:"useEnvVars"`
	KillExisting       bool     `json:"killExisting"`
	SyncCursorSettings bool     `json:"syncCursorSettings"`
	ExtraElectronEnv   bool     `json:"extraElectronEnv"`
	TestURLs           []string `json:"testUrls"`
}

func NewApp() (*App, error) {
	store, err := config.NewStore()
	if err != nil {
		return nil, err
	}
	return &App{store: store}, nil
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) GetDashboard() (DashboardData, error) {
	cfg, err := a.store.LoadConfig()
	if err != nil {
		return DashboardData{}, err
	}
	entries, err := a.store.LoadEntries()
	if err != nil {
		return DashboardData{}, err
	}

	scanned := scanner.ScanPresets()
	entryByPreset := map[string]string{}
	for _, e := range entries {
		if e.PresetID != "" {
			entryByPreset[e.PresetID] = e.ID
		}
	}
	for i := range scanned {
		if eid, ok := entryByPreset[scanned[i].Preset.ID]; ok {
			scanned[i].AlreadyLinked = true
			scanned[i].LinkedEntryID = eid
		}
	}

	health := tester.CheckProxyHealth(cfg.ProxyURL)
	return DashboardData{
		OS:            runtime.GOOS,
		Config:        cfg,
		ProxyHealth:   health,
		ScannedApps:   scanned,
		ManagedList:   entries,
		ConfigBaseDir: a.store.BaseDir(),
	}, nil
}

func (a *App) SaveConfig(cfg config.GlobalConfig) error {
	cfg.ProxyURL = strings.TrimSpace(cfg.ProxyURL)
	if cfg.ProxyURL == "" {
		cfg.ProxyURL = config.DefaultGlobalConfig().ProxyURL
	}
	if !strings.Contains(cfg.ProxyURL, "://") {
		cfg.ProxyURL = "http://" + cfg.ProxyURL
	}
	if err := a.store.SaveConfig(cfg); err != nil {
		return err
	}

	// Re-generate existing launchers so global proxy changes take effect immediately
	entries, err := a.store.LoadEntries()
	if err != nil {
		return nil
	}
	updated := false
	for i := range entries {
		entries[i].ProxyURL = cfg.ProxyURL
		if err := launcher.CreateEntry(a.store, cfg, &entries[i]); err == nil {
			updated = true
		}
	}
	if updated {
		_ = a.store.SaveEntries(entries)
	}
	return nil
}

func (a *App) DetectProxy() string {
	cfg, _ := a.store.LoadConfig()
	return scanner.DetectLocalProxyPort(cfg.ProxyURL)
}

func (a *App) PickAppBinary() (PickedApp, error) {
	opts := wailsRuntime.OpenDialogOptions{
		Title: "选择软件主启动程序",
	}
	if runtime.GOOS == "windows" {
		opts.Filters = []wailsRuntime.FileFilter{
			{DisplayName: "可执行程序 (*.exe)", Pattern: "*.exe"},
			{DisplayName: "所有文件 (*.*)", Pattern: "*.*"},
		}
	} else {
		opts.DefaultDirectory = "/Applications"
		opts.Filters = []wailsRuntime.FileFilter{
			{DisplayName: "应用程序 (*.app)", Pattern: "*.app"},
		}
	}

	selected, err := wailsRuntime.OpenFileDialog(a.ctx, opts)
	if err != nil || selected == "" {
		return PickedApp{}, err
	}

	base := filepath.Base(selected)
	ext := filepath.Ext(base)
	clean := strings.TrimSuffix(base, ext)
	return PickedApp{
		Path:        selected,
		DefaultName: clean + "（走代理）",
	}, nil
}

func (a *App) ListRunningProcesses() ([]scanner.RunningProcess, error) {
	return scanner.ListRunningProcesses()
}

func (a *App) CreateFromPreset(presetID string) (config.ManagedEntry, error) {
	p, ok := preset.FindByID(presetID)
	if !ok {
		return config.ManagedEntry{}, fmt.Errorf("未找到预置模板: %s", presetID)
	}
	scanned := scanner.ScanPresets()
	var targetPath, msix string
	for _, s := range scanned {
		if s.Preset.ID == presetID && s.Detected {
			targetPath = s.DetectedPath
			msix = s.MSIXPackage
			break
		}
	}
	if targetPath == "" {
		return config.ManagedEntry{}, fmt.Errorf("本机未自动检测到 %s，请前往「手动添加软件」选择程序路径", p.Name)
	}

	cfg, err := a.store.LoadConfig()
	if err != nil {
		return config.ManagedEntry{}, err
	}
	return a.CreateEntry(CreateEntryRequest{
		PresetID:           p.ID,
		Name:               p.DefaultShortcut,
		TargetPath:         targetPath,
		MSIXPackage:        msix,
		MacBinaryRel:       p.MacBinaryRel,
		ProxyURL:           cfg.ProxyURL,
		UseCLIArgs:         p.UseCLIArgs,
		UseEnvVars:         p.UseEnvVars,
		KillExisting:       p.KillExisting,
		SyncCursorSettings: p.SyncCursorSettings,
		ExtraElectronEnv:   p.ExtraElectronEnv,
		TestURLs:           p.TestURLs,
	})
}

func (a *App) CreateEntry(req CreateEntryRequest) (config.ManagedEntry, error) {
	if strings.TrimSpace(req.TargetPath) == "" {
		return config.ManagedEntry{}, fmt.Errorf("请先选择软件主启动进程路径")
	}
	cfg, err := a.store.LoadConfig()
	if err != nil {
		return config.ManagedEntry{}, err
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		base := filepath.Base(req.TargetPath)
		name = strings.TrimSuffix(base, filepath.Ext(base)) + "（走代理）"
	}

	abbr := "APP"
	color := "#475569"
	if p, ok := preset.FindByID(req.PresetID); ok {
		abbr = p.Abbr
		color = p.Color
	} else {
		clean := strings.TrimSpace(strings.TrimSuffix(filepath.Base(req.TargetPath), filepath.Ext(req.TargetPath)))
		if len(clean) >= 2 {
			abbr = strings.ToUpper(clean[:2])
		}
	}

	id := fmt.Sprintf("app-%d", time.Now().UnixMilli())
	if req.PresetID != "" {
		id = req.PresetID
	}

	entry := config.ManagedEntry{
		ID:                 id,
		PresetID:           req.PresetID,
		Name:               name,
		Abbr:               abbr,
		Color:              color,
		TargetPath:         strings.TrimSpace(req.TargetPath),
		MSIXPackage:        req.MSIXPackage,
		MacBinaryRel:       req.MacBinaryRel,
		ProxyURL:           strings.TrimSpace(req.ProxyURL),
		UseCLIArgs:         req.UseCLIArgs,
		UseEnvVars:         req.UseEnvVars,
		KillExisting:       req.KillExisting,
		SyncCursorSettings: req.SyncCursorSettings,
		ExtraElectronEnv:   req.ExtraElectronEnv,
		TestURLs:           req.TestURLs,
		CreatedAt:          time.Now().Format("2006-01-02 15:04:05"),
	}

	if err := launcher.CreateEntry(a.store, cfg, &entry); err != nil {
		return config.ManagedEntry{}, err
	}

	entries, _ := a.store.LoadEntries()
	replaced := false
	for i := range entries {
		if entries[i].ID == entry.ID {
			entries[i] = entry
			replaced = true
			break
		}
	}
	if !replaced {
		entries = append([]config.ManagedEntry{entry}, entries...)
	}
	if err := a.store.SaveEntries(entries); err != nil {
		return entry, err
	}
	return entry, nil
}

func (a *App) RemoveEntry(id string, restoreSettings bool) error {
	entries, err := a.store.LoadEntries()
	if err != nil {
		return err
	}
	remaining := make([]config.ManagedEntry, 0, len(entries))
	for _, e := range entries {
		if e.ID == id {
			if err := launcher.RemoveEntry(e, restoreSettings); err != nil {
				return err
			}
			continue
		}
		remaining = append(remaining, e)
	}
	return a.store.SaveEntries(remaining)
}

func (a *App) LaunchEntry(id string) error {
	entries, err := a.store.LoadEntries()
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.ID == id {
			return launcher.LaunchEntry(e)
		}
	}
	return fmt.Errorf("未找到入口: %s", id)
}

func (a *App) TestProxyHealth(proxyURL string) tester.ProxyHealth {
	return tester.CheckProxyHealth(proxyURL)
}

func (a *App) TestURLs(proxyURL string, urls []string) []tester.URLTestResult {
	return tester.TestURLs(proxyURL, urls)
}

func (a *App) TestAllPresets(proxyURL string) []tester.PresetTestResult {
	return tester.TestAllPresets(proxyURL)
}
