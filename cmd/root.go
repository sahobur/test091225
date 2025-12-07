package cmd

import (
	"log/slog"
	"os"

	apiserver "test/cmd/api_server"
	"test/cmd/checker"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:          "pgaas",
	Short:        "pgaas server",
	SilenceUsage: true,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		slog.Error("process stopped with error. exit", slog.Any("error", err))
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(apiserver.Cmd)
	rootCmd.AddCommand(checker.Cmd)
}
