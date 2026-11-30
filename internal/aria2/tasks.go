package aria2

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

// Task represents a single Aria2 download task.
type Task struct {
	GID             string
	Status          string // active, waiting, paused, complete, error, removed
	TotalLength     int64
	CompletedLength int64
	DownloadSpeed   int64
	FileName        string
	ErrorMessage    string
}

// Progress returns completion percentage in [0, 100].
func (t Task) Progress() float64 {
	if t.TotalLength <= 0 {
		return 0
	}
	p := float64(t.CompletedLength) * 100.0 / float64(t.TotalLength)
	if p < 0 {
		return 0
	}
	if p > 100 {
		return 100
	}
	return p
}

type rawAria2Task struct {
	GID             string `json:"gid"`
	Status          string `json:"status"`
	TotalLength     string `json:"totalLength"`
	CompletedLength string `json:"completedLength"`
	DownloadSpeed   string `json:"downloadSpeed"`
	ErrorMessage    string `json:"errorMessage"`
	Files           []struct {
		Path string `json:"path"`
		URIs []struct {
			URI string `json:"uri"`
		} `json:"uris"`
	} `json:"files"`
}

func parseTasks(raw json.RawMessage) ([]Task, error) {
	var items []rawAria2Task
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	out := make([]Task, 0, len(items))
	for _, it := range items {
		total, _ := strconv.ParseInt(it.TotalLength, 10, 64)
		done, _ := strconv.ParseInt(it.CompletedLength, 10, 64)
		speed, _ := strconv.ParseInt(it.DownloadSpeed, 10, 64)
		name := it.GID
		if len(it.Files) > 0 {
			if p := strings.TrimSpace(it.Files[0].Path); p != "" {
				name = filepath.Base(p)
			} else if len(it.Files[0].URIs) > 0 && it.Files[0].URIs[0].URI != "" {
				name = it.Files[0].URIs[0].URI
			}
		}
		out = append(out, Task{
			GID:             it.GID,
			Status:          it.Status,
			TotalLength:     total,
			CompletedLength: done,
			DownloadSpeed:   speed,
			FileName:        name,
			ErrorMessage:    it.ErrorMessage,
		})
	}
	return out, nil
}

// ListTasks fetches active, waiting, and recent stopped tasks from Aria2.
func (c *Client) ListTasks(ctx context.Context, cfg Config) ([]Task, error) {
	keys := []string{"gid", "status", "totalLength", "completedLength", "downloadSpeed", "files", "errorMessage"}
	secret := strings.TrimSpace(cfg.Secret)

	buildParams := func(extra ...any) []any {
		var p []any
		if secret != "" {
			p = append(p, "token:"+secret)
		}
		return append(p, extra...)
	}

	var all []Task

	activeRaw, err := c.call(ctx, cfg.RPCURL, "aria2.tellActive", buildParams(keys))
	if err != nil {
		return nil, err
	}
	if tasks, err := parseTasks(activeRaw); err == nil {
		all = append(all, tasks...)
	}

	waitingRaw, err := c.call(ctx, cfg.RPCURL, "aria2.tellWaiting", buildParams(0, 50, keys))
	if err == nil {
		if tasks, err := parseTasks(waitingRaw); err == nil {
			all = append(all, tasks...)
		}
	}

	stoppedRaw, err := c.call(ctx, cfg.RPCURL, "aria2.tellStopped", buildParams(0, 50, keys))
	if err == nil {
		if tasks, err := parseTasks(stoppedRaw); err == nil {
			all = append(all, tasks...)
		}
	}

	return all, nil
}

// Pause pauses a running task by GID.
func (c *Client) Pause(ctx context.Context, cfg Config, gid string) error {
	return c.callGID(ctx, cfg, "aria2.pause", gid)
}

// Unpause resumes a paused task by GID.
func (c *Client) Unpause(ctx context.Context, cfg Config, gid string) error {
	return c.callGID(ctx, cfg, "aria2.unpause", gid)
}

// Remove removes an active/waiting task or clears a stopped download result.
func (c *Client) Remove(ctx context.Context, cfg Config, gid string) error {
	if err := c.callGID(ctx, cfg, "aria2.forceRemove", gid); err == nil {
		return nil
	}
	return c.callGID(ctx, cfg, "aria2.removeDownloadResult", gid)
}

func (c *Client) callGID(ctx context.Context, cfg Config, method, gid string) error {
	var params []any
	if secret := strings.TrimSpace(cfg.Secret); secret != "" {
		params = append(params, "token:"+secret)
	}
	params = append(params, gid)
	_, err := c.call(ctx, cfg.RPCURL, method, params)
	return err
}

// FormatBytes formats a byte count into a human-readable string.
func FormatBytes(n int64) string {
	if n < 0 {
		n = 0
	}
	const (
		kb = 1024
		mb = 1024 * kb
		gb = 1024 * mb
	)
	switch {
	case n >= gb:
		return fmt.Sprintf("%.2f GB", float64(n)/float64(gb))
	case n >= mb:
		return fmt.Sprintf("%.1f MB", float64(n)/float64(mb))
	case n >= kb:
		return fmt.Sprintf("%.1f KB", float64(n)/float64(kb))
	default:
		return fmt.Sprintf("%d B", n)
	}
}
