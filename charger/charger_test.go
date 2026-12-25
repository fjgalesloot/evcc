package charger

import (
	"maps"
	"testing"
	"time"

	"github.com/evcc-io/evcc/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func customChargerConfig(extra map[string]any) map[string]any {
	res := map[string]any{
		"status":     map[string]any{"source": "const", "value": "B"},
		"enabled":    map[string]any{"source": "const", "value": true},
		"enable":     map[string]any{"source": "js", "script": ""},
		"maxcurrent": map[string]any{"source": "js", "script": ""},
	}
	maps.Copy(res, extra)
	return res
}

func TestCustomChargerWithoutConnectionDuration(t *testing.T) {
	c, err := NewConfigurableFromConfig(t.Context(), customChargerConfig(nil))
	require.NoError(t, err)

	_, ok := api.Cap[api.ConnectionTimer](c)
	assert.False(t, ok, "ConnectionTimer")
}

func TestCustomChargerConnectionDuration(t *testing.T) {
	c, err := NewConfigurableFromConfig(t.Context(), customChargerConfig(map[string]any{
		"connectionduration": map[string]any{"source": "const", "value": 90},
	}))
	require.NoError(t, err)

	ct, ok := api.Cap[api.ConnectionTimer](c)
	require.True(t, ok, "ConnectionTimer")

	d, err := ct.ConnectionDuration()
	require.NoError(t, err)
	assert.Equal(t, 90*time.Second, d)
}

func TestCustomChargerConnectionDurationInvalid(t *testing.T) {
	_, err := NewConfigurableFromConfig(t.Context(), customChargerConfig(map[string]any{
		"connectionduration": map[string]any{"source": "unknown"},
	}))
	require.ErrorContains(t, err, "connectionduration")
}
