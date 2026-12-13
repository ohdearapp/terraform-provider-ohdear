package ohdear

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCanAccessMonitor(t *testing.T) {
	fullAccess := &Me{Teams: []Team{{ID: 1}}, Capabilities: Capabilities{FullAccess: true}}
	assert.True(t, fullAccess.CanAccessMonitor(1, 10))
	assert.False(t, fullAccess.CanAccessMonitor(2, 10))

	scoped := &Me{Teams: []Team{{ID: 1}}, Capabilities: Capabilities{MonitorIDs: []int{10}}}
	assert.True(t, scoped.CanAccessMonitor(1, 10))
	assert.False(t, scoped.CanAccessMonitor(1, 11))
}
