package cmd

import (
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestRunValidatesQPS(t *testing.T) {
	testCases := []struct {
		qps         string
		expectedErr string
	}{
		{"0", "--qps must be at least 1"},
		{"-1", "--qps must be at least 1"},
		// The smallest valid value gets as far as loading the script.
		{"1", "unable to load script file"},
	}

	for _, tc := range testCases {
		t.Run(tc.qps, func(t *testing.T) {
			cmd := &cobra.Command{Use: "run", RunE: runCmdFunc, SilenceUsage: true, SilenceErrors: true}
			RegisterRunFlags(cmd)
			// Normally registered on the root command.
			cmd.Flags().String("permissions-system", "", "")
			cmd.SetArgs([]string{"--qps", tc.qps, filepath.Join(t.TempDir(), "missing.yaml")})

			require.ErrorContains(t, cmd.ExecuteContext(t.Context()), tc.expectedErr)
		})
	}
}
