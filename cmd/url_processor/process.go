package urlprocessor

import (
	"log/slog"

	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{
	Use:   "process",
	Short: "process",
	RunE: func(cmd *cobra.Command, _ []string) error {
		slog.Info("start process")
		return nil
	},
}
