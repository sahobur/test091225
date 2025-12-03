package proxy

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{
	Use:   "proxy",
	Short: "proxy",
	RunE: func(cmd *cobra.Command, _ []string) error {
		slog.Info("starting proxy server")

		http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintln(w, "Hello, World!")
		})

		fmt.Println("proxy server listening on :8080")
		err := http.ListenAndServe(":8080", nil)
		if err != nil {
			fmt.Println("Error starting proxy server:", err)
		}

		return nil
	},
}
