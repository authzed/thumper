package thumperrunner

import (
	"testing"

	"github.com/authzed/internal/thumper/internal/config"

	"github.com/stretchr/testify/require"
)

func TestPrepareRequiresSteps(t *testing.T) {
	oneStep := []config.ScriptStep{{Op: "WriteSchema"}}

	testCases := []struct {
		name        string
		scripts     []*config.Script
		expectedErr string
	}{
		{"omitted", []*config.Script{{Name: "a"}}, `script "a" has no steps`},
		{"empty", []*config.Script{{Name: "a", Steps: []config.ScriptStep{}}}, `script "a" has no steps`},
		{"second script", []*config.Script{{Name: "a", Steps: oneStep}, {Name: "b"}}, `script "b" has no steps`},
		{"one step", []*config.Script{{Name: "a", Steps: oneStep}}, ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			prepared, err := Prepare(tc.scripts)
			if tc.expectedErr != "" {
				require.ErrorContains(t, err, tc.expectedErr)
				return
			}

			require.NoError(t, err)
			require.Len(t, prepared, len(tc.scripts))
		})
	}
}
