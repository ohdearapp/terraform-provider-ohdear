package ohdear

import (
	"context"
	"fmt"
	"slices"
)

// Me is the user behind the API token, with the teams and monitors the token
// can access.
type Me struct {
	Teams        []Team       `json:"teams"`
	Capabilities Capabilities `json:"capabilities"`
}

type Team struct {
	ID int `json:"id"`
}

// Capabilities says what the token may do. A token without full access only
// sees the monitors it was created for.
type Capabilities struct {
	FullAccess bool  `json:"full_access"`
	MonitorIDs []int `json:"monitor_ids"`
}

func (c *Client) GetMe(ctx context.Context) (*Me, error) {
	resp, err := c.R().
		SetContext(ctx).
		SetResult(&Me{}).
		Get("/api/me")
	if err != nil {
		return nil, fmt.Errorf("could not get the user behind the API token: %w", err)
	}

	return resp.Result().(*Me), nil
}

// CanAccessMonitor reports whether the token can see a monitor in this team.
func (m *Me) CanAccessMonitor(teamID, monitorID int) bool {
	inTeam := slices.ContainsFunc(m.Teams, func(team Team) bool {
		return team.ID == teamID
	})
	if !inTeam {
		return false
	}

	if m.Capabilities.FullAccess {
		return true
	}

	return slices.Contains(m.Capabilities.MonitorIDs, monitorID)
}
