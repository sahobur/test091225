package checker

import (
	"log/slog"
	"net"
	"os"

	"test/internal/service/grpcservice"
	api "test/pkg/gen"

	"github.com/spf13/cobra"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

const port = "8088"

var Cmd = &cobra.Command{
	Use:   "checker",
	Short: "run url checker",
	RunE: func(cmd *cobra.Command, _ []string) error {
		slog.Info("start url checker")

		grpcService := grpc.NewServer(
			grpc.Creds(insecure.NewCredentials()),
		)
		reflection.Register(grpcService)

		checkSvc := grpcservice.NewCheckerService()
		api.RegisterApiServer(grpcService, checkSvc)

		listener, err := net.Listen("tcp", ":"+port)
		if err != nil {
			slog.Error("failed to listen: %v", slog.Any("error", err))
			os.Exit(1)
		}
		slog.Info("start grpc server", slog.String("port", port))
		if err := grpcService.Serve(listener); err != nil {
			slog.Error("failed to serve: %v", slog.Any("error", err))
			os.Exit(1)
		}

		return nil
	},
}
