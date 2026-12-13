package ohdear

import (
	"context"
	"fmt"
)

type Monitor struct {
	ID     int
	URL    string
	TeamID int `json:"team_id"`
	Checks []Check

	SendReportToEmails []string `json:"send_report_to_emails"`

	// MarkedForDeletionAt is set once the monitor is deleted. The API keeps
	// returning it until a queued job removes it.
	MarkedForDeletionAt string `json:"marked_for_deletion_at"`
}

func (c *Client) GetMonitor(ctx context.Context, id int) (*Monitor, error) {
	resp, err := c.R().
		SetContext(ctx).
		SetResult(&Monitor{}).
		Get(fmt.Sprintf("/api/monitors/%d", id))
	if err != nil {
		return nil, fmt.Errorf("could not get monitor %d: %w", id, err)
	}

	return resp.Result().(*Monitor), nil
}

// AddMonitor creates an HTTP monitor. With nil checks, the API enables its own
// default checks.
func (c *Client) AddMonitor(ctx context.Context, url string, teamID int, checks []string) (*Monitor, error) {
	body := map[string]any{
		"url":     url,
		"type":    "http",
		"team_id": teamID,
	}
	if checks != nil {
		body["checks"] = checks
	}

	resp, err := c.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&Monitor{}).
		Post("/api/monitors")
	if err != nil {
		return nil, fmt.Errorf("could not add monitor: %w", err)
	}

	return resp.Result().(*Monitor), nil
}

// UpdateMonitorURL changes the URL of a monitor and keeps its history. The API
// adds or removes the checks that only work on https.
//
// The API empties send_report_to_emails when a PUT leaves it out. So this
// reads the current list first and sends it along unchanged.
func (c *Client) UpdateMonitorURL(ctx context.Context, id int, url string) error {
	monitor, err := c.GetMonitor(ctx, id)
	if err != nil {
		return err
	}

	_, err = c.R().
		SetContext(ctx).
		SetBody(map[string]any{
			"url":                   url,
			"send_report_to_emails": append([]string{}, monitor.SendReportToEmails...),
		}).
		Put(fmt.Sprintf("/api/monitors/%d", id))
	if err != nil {
		return fmt.Errorf("could not update monitor %d: %w", id, err)
	}

	return nil
}

func (c *Client) RemoveMonitor(ctx context.Context, id int) error {
	if _, err := c.R().SetContext(ctx).Delete(fmt.Sprintf("/api/monitors/%d", id)); err != nil {
		return fmt.Errorf("could not remove monitor %d: %w", id, err)
	}

	return nil
}
