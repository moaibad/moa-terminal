// Package client finds and talks to a running moa daemon. Used by the Wails
// app (to locate/start the daemon) and by `moa_daemon hook|statusline`.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"moa/proto"
)

// Discover reads state/daemon.json.
func Discover(daemonFile string) (proto.DaemonInfo, error) {
	var info proto.DaemonInfo
	b, err := os.ReadFile(daemonFile)
	if err != nil {
		return info, err
	}
	err = json.Unmarshal(b, &info)
	return info, err
}

func baseURL(info proto.DaemonInfo) string { return "http://127.0.0.1:" + strconv.Itoa(info.Port) }

// Ping checks the daemon is alive and the token matches.
func Ping(ctx context.Context, info proto.DaemonInfo) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL(info)+"/health", nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-Moa-Token", info.Token)
	resp, err := (&http.Client{Timeout: 2 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("daemon health: %s", resp.Status)
	}
	return nil
}

// Alive discovers and pings in one step.
func Alive(daemonFile string) (proto.DaemonInfo, bool) {
	info, err := Discover(daemonFile)
	if err != nil {
		return info, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return info, Ping(ctx, info) == nil
}

// Ingest forwards a hook/statusline payload to the daemon.
func Ingest(ctx context.Context, info proto.DaemonInfo, kind, moaSessionID string, payload []byte) error {
	u := baseURL(info) + "/ingest?kind=" + kind + "&session=" + moaSessionID
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("X-Moa-Token", info.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 3 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}
