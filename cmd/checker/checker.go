package checker

import (
	"log/slog"
	"net/http"

	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{
	Use:   "checker",
	Short: "run url checker",
	RunE: func(cmd *cobra.Command, _ []string) error {
		slog.Info("start url checker")

		return nil
	},
}

func checkUrl(url string) bool {
	slog.Info("check url", slog.String("url", url)) // TODO: check url)
	res, err := http.Get(url)
	if err != nil {
		return false
	}

	defer res.Body.Close()

	return res.StatusCode == http.StatusOK
}
