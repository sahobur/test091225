package grpcservice

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"test/internal/model"
	api "test/pkg/gen"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	Responses []model.DomainsStatusResponse
	index     int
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

	wg := sync.WaitGroup{}

	for _, u := range req.Domains { //TODO: make results persistent
		wg.Go(func() {
			if checkUrl(u) {
				slog.Info("check domain", slog.String("url", u), slog.String("status", "is ok"))
				ds[u] = true
			} else {
				slog.Info("check domain", slog.String("url", u), slog.String("status", "is not ok"))
				ds[u] = false
			}
		})
	}

	wg.Wait()

	index++

	Responses = append(Responses, model.DomainsStatusResponse{
		DomainsStatus: ds,
		LinksNum:      index,
	})

	// fmt.Printf("---------------------------------------\n%+v\n", Responses)
	return &api.GetDomainsStatusResponse{
		DomainStatus: ds,
		LinksNum:     int32(index),
	}, nil
}

func checkUrl(url string) bool {
	slog.Info("check url", slog.String("url", url)) // TODO: check url)

	resp, err := http.Get(ensureHTTP(url))
	if err != nil {
		slog.Error("Error making request", slog.String("error", err.Error()))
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

func SaveToFile(ds []model.DomainsStatusResponse) error {

	return nil
}
