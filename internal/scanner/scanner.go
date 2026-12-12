package scanner

import (
	"fmt"
	"net"
	"time"

	"github.com/zlhy7/soloproxy/internal/preset"
)

// PresetScanItem describes whether a built-in preset app was detected on this machine.
type PresetScanItem struct {
	Preset        preset.AppPreset `json:"preset"`
	Detected      bool             `json:"detected"`
	DetectedPath  string           `json:"detectedPath,omitempty"`
	MSIXPackage   string           `json:"msixPackage,omitempty"`
	AlreadyLinked bool             `json:"alreadyLinked"`
	LinkedEntryID string           `json:"linkedEntryId,omitempty"`
}

// RunningProcess represents a running application process the user can pick from.
type RunningProcess struct {
	PID  int    `json:"pid"`
	Name string `json:"name"`
	Path string `json:"path"`
}

// DetectLocalProxyPort probes common local HTTP/mixed proxy ports and returns the first open one.
func DetectLocalProxyPort(preferred string) string {
	candidates := []string{preferred, "http://127.0.0.1:10808", "http://127.0.0.1:1087", "http://127.0.0.1:7890", "http://127.0.0.1:7897", "http://127.0.0.1:10809"}
	seen := map[string]bool{}
	for _, c := range candidates {
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		host := c
		if len(host) > 7 && host[:7] == "http://" {
			host = host[7:]
		} else if len(host) > 8 && host[:8] == "https://" {
			host = host[8:]
		}
		conn, err := net.DialTimeout("tcp", host, 300*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return fmt.Sprintf("http://%s", host)
		}
	}
	return preferred
}
