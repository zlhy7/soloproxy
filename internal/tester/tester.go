package tester

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/zlhy7/soloproxy/internal/preset"
)

type ProxyHealth struct {
	ProxyURL   string `json:"proxyUrl"`
	TCPReach   bool   `json:"tcpReach"`
	LatencyMs  int64  `json:"latencyMs"`
	ExitIP     string `json:"exitIp,omitempty"`
	ExitRegion string `json:"exitRegion,omitempty"`
	ExitOrg    string `json:"exitOrg,omitempty"`
	Error      string `json:"error,omitempty"`
}

type URLTestResult struct {
	URL        string `json:"url"`
	OK         bool   `json:"ok"`
	StatusCode int    `json:"statusCode"`
	LatencyMs  int64  `json:"latencyMs"`
	Error      string `json:"error,omitempty"`
}

type PresetTestResult struct {
	PresetID     string          `json:"presetId"`
	Name         string          `json:"name"`
	ExpectedHint string          `json:"expectedHint"`
	AllOK        bool            `json:"allOk"`
	Results      []URLTestResult `json:"results"`
}

func newProxyClient(proxyRaw string, timeout time.Duration) (*http.Client, *url.URL, error) {
	if !strings.Contains(proxyRaw, "://") {
		proxyRaw = "http://" + proxyRaw
	}
	u, err := url.Parse(proxyRaw)
	if err != nil {
		return nil, nil, err
	}
	transport := &http.Transport{
		Proxy: http.ProxyURL(u),
		DialContext: (&net.Dialer{
			Timeout: timeout,
		}).DialContext,
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
	}
	return &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}, u, nil
}

// CheckProxyHealth verifies local TCP port reachability and queries exit IP via ipinfo.io.
func CheckProxyHealth(proxyRaw string) ProxyHealth {
	res := ProxyHealth{ProxyURL: proxyRaw}
	client, u, err := newProxyClient(proxyRaw, 6*time.Second)
	if err != nil {
		res.Error = "代理地址格式无效: " + err.Error()
		return res
	}

	start := time.Now()
	conn, err := net.DialTimeout("tcp", u.Host, 2*time.Second)
	if err != nil {
		res.Error = fmt.Sprintf("本地代理端口 %s 未监听或不可达", u.Host)
		return res
	}
	_ = conn.Close()
	res.TCPReach = true
	res.LatencyMs = time.Since(start).Milliseconds()

	req, err := http.NewRequest(http.MethodGet, "https://ipinfo.io/json", nil)
	if err != nil {
		return res
	}
	req.Header.Set("User-Agent", "SoloProxy/0.1")
	resp, err := client.Do(req)
	if err != nil {
		res.Error = "端口在线，但出口探测失败: " + err.Error()
		return res
	}
	defer resp.Body.Close()

	var info struct {
		IP      string `json:"ip"`
		Country string `json:"country"`
		Region  string `json:"region"`
		Org     string `json:"org"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&info); err == nil {
		res.ExitIP = info.IP
		res.ExitRegion = strings.TrimSpace(info.Country + " " + info.Region)
		res.ExitOrg = info.Org
	}
	return res
}

// TestURLs probes official endpoints concurrently through the given proxy.
// Any HTTP response code (e.g. 200, 301, 401, 403, 404) confirms that DNS + Proxy + TLS + Server are reachable.
func TestURLs(proxyRaw string, urls []string) []URLTestResult {
	results := make([]URLTestResult, len(urls))
	client, _, err := newProxyClient(proxyRaw, 8*time.Second)
	if err != nil {
		for i, target := range urls {
			results[i] = URLTestResult{URL: target, OK: false, Error: "代理地址无效: " + err.Error()}
		}
		return results
	}

	var wg sync.WaitGroup
	for i, raw := range urls {
		target := strings.TrimSpace(raw)
		if target == "" {
			continue
		}
		wg.Add(1)
		go func(idx int, endpoint string) {
			defer wg.Done()
			start := time.Now()
			req, reqErr := http.NewRequest(http.MethodGet, endpoint, nil)
			if reqErr != nil {
				results[idx] = URLTestResult{URL: endpoint, OK: false, Error: reqErr.Error()}
				return
			}
			req.Header.Set("User-Agent", "SoloProxy/0.1")
			resp, doErr := client.Do(req)
			elapsed := time.Since(start).Milliseconds()
			if doErr != nil {
				results[idx] = URLTestResult{
					URL:       endpoint,
					OK:        false,
					LatencyMs: elapsed,
					Error:     doErr.Error(),
				}
				return
			}
			_ = resp.Body.Close()
			results[idx] = URLTestResult{
				URL:        endpoint,
				OK:         resp.StatusCode > 0 && resp.StatusCode < 500,
				StatusCode: resp.StatusCode,
				LatencyMs:  elapsed,
			}
		}(i, target)
	}
	wg.Wait()
	return results
}

// TestAllPresets runs connectivity checks for all 4 built-in presets concurrently.
func TestAllPresets(proxyRaw string) []PresetTestResult {
	presets := preset.BuiltinPresets()
	out := make([]PresetTestResult, len(presets))
	var wg sync.WaitGroup
	for i, p := range presets {
		wg.Add(1)
		go func(idx int, item preset.AppPreset) {
			defer wg.Done()
			res := TestURLs(proxyRaw, item.TestURLs)
			allOK := len(res) > 0
			for _, r := range res {
				if !r.OK {
					allOK = false
					break
				}
			}
			out[idx] = PresetTestResult{
				PresetID:     item.ID,
				Name:         item.Name,
				ExpectedHint: item.ExpectedHint,
				AllOK:        allOK,
				Results:      res,
			}
		}(i, p)
	}
	wg.Wait()
	return out
}
