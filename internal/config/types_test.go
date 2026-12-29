package config

import (
	"testing"
	"time"

	"github.com/goccy/go-yaml"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/structpb"
)

func TestScriptRecordTTL(t *testing.T) {
	testCases := []struct {
		name     string
		yaml     string
		expected time.Duration
	}{
		{
			name:     "absent",
			yaml:     "name: s\nsteps: []\n",
			expected: 0,
		},
		{
			name:     "seconds",
			yaml:     "name: s\nrecordTtl: 30s\nsteps: []\n",
			expected: 30 * time.Second,
		},
		{
			name:     "minutes",
			yaml:     "name: s\nrecordTtl: 5m\nsteps: []\n",
			expected: 5 * time.Minute,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var script Script
			require.NoError(t, yaml.Unmarshal([]byte(tc.yaml), &script))
			require.Equal(t, tc.expected, script.RecordTTL)
		})
	}
}

func TestStepContextNumbers(t *testing.T) {
	testCases := []struct {
		name     string
		context  string
		expected map[string]any
	}{
		{
			name:     "positive integer",
			context:  "{value: 4}",
			expected: map[string]any{"value": float64(4)},
		},
		{
			name:     "zero",
			context:  "{value: 0}",
			expected: map[string]any{"value": float64(0)},
		},
		{
			name:     "negative integer",
			context:  "{value: -4}",
			expected: map[string]any{"value": float64(-4)},
		},
		{
			name:     "float",
			context:  "{value: 3.14159}",
			expected: map[string]any{"value": 3.14159},
		},
		{
			name:    "integers in nested object and list",
			context: "{object: {value: 4}, list: [1, 0, -1]}",
			expected: map[string]any{
				"object": map[string]any{"value": float64(4)},
				"list":   []any{float64(1), float64(0), float64(-1)},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var script Script
			require.NoError(t, yaml.Unmarshal([]byte("name: s\nsteps:\n- op: CheckPermission\n  context: "+tc.context+"\n"), &script))
			require.Equal(t, tc.expected, (*structpb.Struct)(script.Steps[0].Context).AsMap())
		})
	}
}

func TestStepContextUnsupportedType(t *testing.T) {
	var script Script
	err := yaml.Unmarshal([]byte("name: s\nsteps:\n- op: CheckPermission\n  context: {value: !!timestamp 2024-01-01}\n"), &script)
	require.ErrorContains(t, err, "unsupported type time.Time for key `.value`")
}
