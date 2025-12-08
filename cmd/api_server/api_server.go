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

const restAddr = ":8080"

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

		grpcClient := api.NewApiClient(conn)

		srv := service.NewApiServer(restAddr, grpcClient)

		handler := handler.NewHandler(srv)

		http.HandleFunc("/check", handler.CheckHandler)
		http.HandleFunc("/reports", handler.ReportsHandler)

		slog.Info("Server listening on", slog.String("interface", restAddr))

		err = http.ListenAndServe(":8080", nil)
		if err != nil {
			fmt.Println("Error starting server:", err)
		}

		return nil
	},
}
