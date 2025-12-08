package checker

import (
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"test/internal/service/grpcservice"
	api "test/pkg/gen"

	"github.com/lmittmann/tint"
	"github.com/spf13/cobra"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

const port = "8088"
const path = "data.json"

var Cmd = &cobra.Command{
	Use:   "checker",
	Short: "run url checker",
	RunE: func(cmd *cobra.Command, _ []string) error {
		slog.Info("start url checker")
		ctx, cancel := signal.NotifyContext(cmd.Context(), syscall.SIGINT, syscall.SIGTERM)
		defer cancel()
		w := os.Stderr
		slog.SetDefault(slog.New(
			tint.NewHandler(w, &tint.Options{
				Level:      slog.LevelDebug,
				TimeFormat: time.TimeOnly,
				AddSource:  true,
			}),
		))

		grpcService := grpc.NewServer(
			grpc.Creds(insecure.NewCredentials()),
		)
		reflection.Register(grpcService)

		checkSvc := grpcservice.NewCheckerService(path)
		data, err := checkSvc.LoadFromFile()
		if err != nil && err != grpcservice.ErrFileNotExist {
			slog.Error("error loading data from file", slog.Any("error", err))
			return err
		}

		checkSvc.Data.Responses = data

		api.RegisterApiServer(grpcService, checkSvc)

		listener, err := net.Listen("tcp", ":"+port)
		if err != nil {
			slog.Error("failed to listen: %v", slog.Any("error", err))
			os.Exit(1)
		}
		slog.Info("start grpc server", slog.String("port", port))
		go func() {
			err := grpcService.Serve(listener)
			if err != nil {
				slog.Error("failed to serve: %v", slog.Any("error", err))
				os.Exit(1)
			}
		}()

		<-ctx.Done()
		slog.Info("shutting down gRPC server")
		grpcService.GracefulStop()
		slog.Info("gRPC server stopped, savig data to file")
		err = checkSvc.SaveToFile(checkSvc.Data.Responses)
		if err != nil {
			slog.Error("error saving data to file", slog.Any("error", err))
			return err
		}

		slog.Info("data saved to file")

		return nil
	},
}
