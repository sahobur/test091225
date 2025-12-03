package cmd

import (
	"log/slog"
	"os"

	"test/cmd/server"
	urlprocessor "test/cmd/url_processor"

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
	rootCmd.AddCommand(server.Cmd)
	rootCmd.AddCommand(urlprocessor.Cmd)
}
