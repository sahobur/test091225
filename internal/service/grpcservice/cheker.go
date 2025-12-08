package grpcservice

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"test/internal/model"
	api "test/pkg/gen"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type checkerService struct {
	api.UnimplementedApiServer
}

func NewCheckerService() api.ApiServer {
	return &checkerService{}
}

func (c *checkerService) GetDomainsStatus(ctx context.Context, req *api.GetDomainsRequest) (
	*api.GetDomainsStatusResponse, error) {

	ds := make(model.DomainsStatus)

	if len(req.Domains) == 0 {
		return &api.GetDomainsStatusResponse{}, status.Error(codes.InvalidArgument, "domains list is empty")
	}

	for _, u := range req.Domains { //TODO: make results persistent
		if checkUrl(u) {
			slog.Info("check domain", slog.String("url", u), slog.String("status", "is ok"))
			ds[u] = true
		} else {
			slog.Info("check domain", slog.String("url", u), slog.String("status", "is not ok"))
			ds[u] = false
		}
	}
	fmt.Printf("============\n%+v", ds)
	return &api.GetDomainsStatusResponse{
		DomainStatus: ds,
		LinksNum:     1111,
	}, nil
}

func checkUrl(url string) bool {
	slog.Info("check url", slog.String("url", url)) // TODO: check url)

	resp, err := http.Get(ensureHTTP(url))
	if err != nil {
		fmt.Printf("Error making request: %v\n", err)
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}

func ensureHTTP(url string) string {
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return "http://" + url
	}
	return url
}
