package apiserver

import (
	"fmt"
	"log/slog"
	"net/http"
	"test/internal/handler"

	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{
	Use:   "server",
	Short: "run rest api server",
	RunE: func(cmd *cobra.Command, _ []string) error {
		slog.Info("api server start")

		http.HandleFunc("/check", handler.CheckHandler)
		//http.HandleFunc("/status", statusHandler)

		fmt.Println("Server listening on :8080")
		err := http.ListenAndServe(":8080", nil)
		if err != nil {
			fmt.Println("Error starting server:", err)
		}

		return nil
	},
}
