package preset

// AppPreset defines a built-in software template with detection rules and official test endpoints.
type AppPreset struct {
	ID                 string   `json:"id"`
	Name               string   `json:"name"`
	DefaultShortcut    string   `json:"defaultShortcut"`
	Abbr               string   `json:"abbr"`
	Color              string   `json:"color"`
	Description        string   `json:"description"`
	ModeLabel          string   `json:"modeLabel"`
	UseCLIArgs         bool     `json:"useCliArgs"`
	UseEnvVars         bool     `json:"useEnvVars"`
	KillExisting       bool     `json:"killExisting"`
	SyncCursorSettings bool     `json:"syncCursorSettings"`
	ExtraElectronEnv   bool     `json:"extraElectronEnv"`
	TestURLs           []string `json:"testUrls"`
	ExpectedHint       string   `json:"expectedHint"`
	// Windows detection
	WinMSIXName    string   `json:"winMsixName,omitempty"`
	WinMSIXRelExe  string   `json:"winMsixRelExe,omitempty"`
	WinExeNames    []string `json:"winExeNames"`
	WinSearchPaths []string `json:"winSearchPaths"`
	// macOS detection
	MacAppNames  []string `json:"macAppNames"`
	MacBinaryRel string   `json:"macBinaryRel"`
}

// BuiltinPresets returns the 4 built-in templates: ChatGPT, Cursor, Antigravity, Orca.
func BuiltinPresets() []AppPreset {
	return []AppPreset{
		{
			ID:                 "chatgpt",
			Name:               "ChatGPT",
			DefaultShortcut:    "ChatGPT（走代理）",
			Abbr:               "CG",
			Color:              "#10a37f",
			Description:        "覆盖界面层与内置 codex 后端，支持 Windows MSIX 动态路径",
			ModeLabel:          "双通道 (CLI + ENV)",
			UseCLIArgs:         true,
			UseEnvVars:         true,
			KillExisting:       true,
			SyncCursorSettings: false,
			ExtraElectronEnv:   false,
			TestURLs:           []string{"https://chatgpt.com", "https://api.openai.com"},
			ExpectedHint:       "200 / 401 (TLS 通达)",
			WinMSIXName:        "OpenAI.Codex",
			WinMSIXRelExe:      `app\ChatGPT.exe`,
			WinExeNames:        []string{"ChatGPT.exe"},
			WinSearchPaths: []string{
				`%LOCALAPPDATA%\Programs\ChatGPT\ChatGPT.exe`,
				`%ProgramFiles%\ChatGPT\ChatGPT.exe`,
			},
			MacAppNames:  []string{"ChatGPT.app"},
			MacBinaryRel: "Contents/MacOS/ChatGPT",
		},
		{
			ID:                 "cursor",
			Name:               "Cursor",
			DefaultShortcut:    "Cursor（走代理）",
			Abbr:               "CU",
			Color:              "#2563eb",
			Description:        "三通道注入，自动联动 settings.json (http.proxySupport=override)",
			ModeLabel:          "三通道 (含 settings.json)",
			UseCLIArgs:         true,
			UseEnvVars:         true,
			KillExisting:       true,
			SyncCursorSettings: true,
			ExtraElectronEnv:   false,
			TestURLs:           []string{"https://api2.cursor.sh", "https://api.anthropic.com", "https://api.openai.com"},
			ExpectedHint:       "200 / 401 / 404 + 支持地区",
			WinExeNames:        []string{"Cursor.exe"},
			WinSearchPaths: []string{
				`%LOCALAPPDATA%\Programs\cursor\Cursor.exe`,
				`%ProgramFiles%\cursor\Cursor.exe`,
				`D:\Program Files\cursor\Cursor.exe`,
			},
			MacAppNames:  []string{"Cursor.app"},
			MacBinaryRel: "Contents/MacOS/Cursor",
		},
		{
			ID:                 "antigravity",
			Name:               "Antigravity",
			DefaultShortcut:    "Antigravity（走代理）",
			Abbr:               "AG",
			Color:              "#7c3aed",
			Description:        "覆盖主进程与 language_server / sidecar，附带出口地区检测",
			ModeLabel:          "双通道 (含 sidecar)",
			UseCLIArgs:         true,
			UseEnvVars:         true,
			KillExisting:       true,
			SyncCursorSettings: false,
			ExtraElectronEnv:   false,
			TestURLs:           []string{"https://daily-cloudcode-pa.googleapis.com/v1internal:loadCodeAssist", "https://antigravity.google"},
			ExpectedHint:       "401 / 200 + 非受限地区",
			WinExeNames:        []string{"Antigravity.exe"},
			WinSearchPaths: []string{
				`%LOCALAPPDATA%\Programs\antigravity\Antigravity.exe`,
				`%ProgramFiles%\Antigravity\Antigravity.exe`,
			},
			MacAppNames:  []string{"Antigravity.app"},
			MacBinaryRel: "Contents/MacOS/Antigravity",
		},
		{
			ID:                 "orca",
			Name:               "Orca",
			DefaultShortcut:    "Orca（走代理）",
			Abbr:               "OR",
			Color:              "#0ea5e9",
			Description:        "覆盖 Electron 外壳、orca-sidecar 与派生 Agent 终端",
			ModeLabel:          "双通道 (含 orca-sidecar)",
			UseCLIArgs:         true,
			UseEnvVars:         true,
			KillExisting:       true,
			SyncCursorSettings: false,
			ExtraElectronEnv:   true,
			TestURLs:           []string{"https://api.anthropic.com", "https://api.openai.com"},
			ExpectedHint:       "401 / 200 (TLS 通达)",
			WinExeNames:        []string{"Orca.exe"},
			WinSearchPaths: []string{
				`%LOCALAPPDATA%\Programs\orca\Orca.exe`,
				`%ProgramFiles%\Orca\Orca.exe`,
			},
			MacAppNames:  []string{"Orca.app"},
			MacBinaryRel: "Contents/MacOS/Orca",
		},
	}
}

func FindByID(id string) (AppPreset, bool) {
	for _, p := range BuiltinPresets() {
		if p.ID == id {
			return p, true
		}
	}
	return AppPreset{}, false
}
