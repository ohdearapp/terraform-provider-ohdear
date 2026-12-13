package ohdear

import (
	"context"
	"fmt"
)

const (
	UptimeCheck            = "uptime"
	BrokenLinksCheck       = "broken_links"
	CertificateHealthCheck = "certificate_health"
	MixedContentCheck      = "mixed_content"
	PerformanceCheck       = "performance"
	DNSCheck               = "dns"
)

// ManagedChecks are the check types the provider's checks block sets.
var ManagedChecks = []string{
	UptimeCheck,
	BrokenLinksCheck,
	CertificateHealthCheck,
	MixedContentCheck,
	DNSCheck,
}

type Check struct {
	ID      int    `json:"id"`
	Type    string `json:"type"`
	Enabled bool   `json:"enabled"`
}

func (c *Client) EnableCheck(ctx context.Context, id int) error {
	if _, err := c.R().SetContext(ctx).Post(fmt.Sprintf("/api/checks/%d/enable", id)); err != nil {
		return fmt.Errorf("could not enable check %d: %w", id, err)
	}
	return nil
}

func (c *Client) DisableCheck(ctx context.Context, id int) error {
	if _, err := c.R().SetContext(ctx).Post(fmt.Sprintf("/api/checks/%d/disable", id)); err != nil {
		return fmt.Errorf("could not disable check %d: %w", id, err)
	}
	return nil
}
