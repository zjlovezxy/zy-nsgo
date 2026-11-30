package cms

import (
	"context"
	"sync"
	"time"
)

// SiteHealthStatus represents the latest availability check state of a source.
type SiteHealthStatus string

const (
	HealthUnknown  SiteHealthStatus = ""
	HealthChecking SiteHealthStatus = "checking"
	HealthOK       SiteHealthStatus = "ok"
	HealthFailed   SiteHealthStatus = "failed"
)

// SiteCheckResult records the outcome of probing a single CMS source.
type SiteCheckResult struct {
	Key       string
	Status    SiteHealthStatus
	LatencyMS int64
	Error     string
}

// CheckSite probes a single CMS source by requesting its category list.
func (c *Client) CheckSite(ctx context.Context, site Site) SiteCheckResult {
	start := time.Now()
	_, err := c.Categories(ctx, site)
	elapsed := time.Since(start).Milliseconds()
	if err != nil {
		return SiteCheckResult{
			Key:       site.Key,
			Status:    HealthFailed,
			LatencyMS: elapsed,
			Error:     err.Error(),
		}
	}
	return SiteCheckResult{
		Key:       site.Key,
		Status:    HealthOK,
		LatencyMS: elapsed,
	}
}

// CheckSites concurrently probes all provided sites with bounded concurrency and per-site timeout.
// If onResult is non-nil, it is invoked as each site finishes.
func (c *Client) CheckSites(ctx context.Context, sites []Site, concurrency int, perSiteTimeout time.Duration, onResult func(SiteCheckResult)) []SiteCheckResult {
	if len(sites) == 0 {
		return nil
	}
	if concurrency <= 0 {
		concurrency = 6
	}
	if perSiteTimeout <= 0 {
		perSiteTimeout = 8 * time.Second
	}

	results := make([]SiteCheckResult, len(sites))
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup

	for i, s := range sites {
		wg.Add(1)
		go func(idx int, site Site) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				res := SiteCheckResult{
					Key:    site.Key,
					Status: HealthFailed,
					Error:  ctx.Err().Error(),
				}
				results[idx] = res
				if onResult != nil {
					onResult(res)
				}
				return
			}

			siteCtx, cancel := context.WithTimeout(ctx, perSiteTimeout)
			res := c.CheckSite(siteCtx, site)
			cancel()

			results[idx] = res
			if onResult != nil {
				onResult(res)
			}
		}(i, s)
	}
	wg.Wait()
	return results
}
