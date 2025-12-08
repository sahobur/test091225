package apiserver

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"test/internal/handler"
	"test/internal/service"
	api "test/pkg/gen"
	"time"

	"github.com/lmittmann/tint"
	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{
	Use:   "server",
	Short: "run rest api server",
	RunE: func(cmd *cobra.Command, _ []string) error {
		w := os.Stderr
		slog.SetDefault(slog.New(
			tint.NewHandler(w, &tint.Options{
				Level:      slog.LevelDebug,
				TimeFormat: time.TimeOnly,
				AddSource:  true,
			}),
		))

		slog.Info("api server start")

		conn, err := service.NewGrpcConn()
		if err != nil {
			return err
		}

		client := api.NewApiClient(conn)

		srv := service.NewApiServer(":8080", client)

		handler := handler.NewHandler(srv)

		http.HandleFunc("/check", handler.CheckHandler)
		http.HandleFunc("/reports", handler.ReportsHandler)

		fmt.Println("Server listening on :8080")
		err = http.ListenAndServe(":8080", nil)
		if err != nil {
			fmt.Println("Error starting server:", err)
		}

		return nil
	},
}
