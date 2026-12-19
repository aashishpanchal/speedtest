package gox

import (
	"context"
	"sync"
	"time"

	"speedtest/units"

	"github.com/showwin/speedtest-go/speedtest"
)

// How many of the quickest servers get a full ping test before one is picked.
const candidates = 5

// TestResult is one test run. The json names are what the React code reads.
type TestResult struct {
	Timestamp       string  `json:"timestamp"`
	Server          string  `json:"server"`
	Sponsor         string  `json:"sponsor"`
	PingMS          float64 `json:"ping_ms"`
	JitterMS        float64 `json:"jitter_ms"`
	MinLatencyMS    float64 `json:"min_latency_ms"`
	MaxLatencyMS    float64 `json:"max_latency_ms"`
	DownloadMbps    float64 `json:"download_mbps"`
	UploadMbps      float64 `json:"upload_mbps"`
	TotalDuration   string  `json:"total_duration"`
	DownloadSuccess bool    `json:"download_success"`
	UploadSuccess   bool    `json:"upload_success"`
}

// bestServer picks the test server with the lowest ping. These are public
// speedtest servers on the internet, not this Go server.
func bestServer(servers speedtest.Servers) (*speedtest.Server, error) {
	// Reachable servers only, quickest first.
	list := *servers.Available()
	if len(list) > candidates {
		list = list[:candidates]
	}
	if len(list) == 0 {
		return nil, speedtest.ErrServerNotFound
	}
	// Ping them all at the same time. Each goroutine writes only its own slot.
	errs := make([]error, len(list))
	var wg sync.WaitGroup
	for i, server := range list {
		wg.Go(func() {
			errs[i] = server.PingTest(nil)
		})
	}
	wg.Wait()
	// Keep the fastest one whose ping worked.
	var best *speedtest.Server
	for i, server := range list {
		if errs[i] == nil &&
			server.Latency > 0 &&
			(best == nil || server.Latency < best.Latency) {
			best = server
		}
	}
	if best == nil {
		return nil, speedtest.ErrServerNotFound
	}
	return best, nil
}

// live forwards the current speed to onSpeed a few times a second.
func live(onSpeed func(mbps float64)) func(speedtest.ByteRate) {
	var last time.Time
	return func(rate speedtest.ByteRate) {
		if time.Since(last) < 200*time.Millisecond {
			return
		}
		last = time.Now()
		onSpeed(rate.Mbps())
	}
}

// RunTest runs the steps in order: find a server, download, then upload.
// onStage is called as each step starts, and with an empty stage at the end.
// onSpeed is called with the live speed during download and upload.
func RunTest(onStage func(stage string, result TestResult), onSpeed func(mbps float64)) error {
	start := time.Now()
	// A new client for every run, so old traffic counts are not reused.
	client := speedtest.New()
	// Give up if the server list takes too long.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	servers, err := client.FetchServerListContext(ctx)
	if err != nil {
		return err
	}
	s, err := bestServer(servers)
	if err != nil {
		return err
	}
	// Ping and jitter are already known from choosing the server.
	result := TestResult{
		Timestamp:    start.Format(time.RFC3339),
		Server:       s.Name,
		Sponsor:      s.Sponsor,
		PingMS:       units.Ms(s.Latency),
		JitterMS:     units.Ms(s.Jitter),
		MinLatencyMS: units.Ms(s.MinLatency),
		MaxLatencyMS: units.Ms(s.MaxLatency),
	}
	// Download: speedtest server -> this machine.
	onStage("download", result)
	client.SetCallbackDownload(live(onSpeed))
	if err := s.DownloadTest(); err == nil && s.DLSpeed > 0 {
		result.DownloadMbps = s.DLSpeed.Mbps()
		result.DownloadSuccess = true
	}
	// Let download traffic finish so it does not slow the upload.
	client.Wait()
	// Upload: this machine -> speedtest server.
	onStage("upload", result)
	client.SetCallbackUpload(live(onSpeed))
	if err := s.UploadTest(); err == nil && s.ULSpeed > 0 {
		result.UploadMbps = s.ULSpeed.Mbps()
		result.UploadSuccess = true
	}
	// An empty stage means the test is over.
	result.TotalDuration = time.Since(start).Round(time.Millisecond).String()
	onStage("", result)
	return nil
}
