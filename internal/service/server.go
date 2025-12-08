package service

import (
	"context"
	"errors"
	"maps"
	"sort"
	"test/internal/model"
	api "test/pkg/gen"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const addr = "localhost:8088"

type ApiServer struct {
	listen     string
	grpcClient api.ApiClient
}

func NewApiServer(listen string, grpcClient api.ApiClient) ApiServer {
	return ApiServer{
		listen:     listen,
		grpcClient: grpcClient,
	}
}

func NewGrpcConn() (*grpc.ClientConn, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return conn, nil
}

func (s *ApiServer) QueueRequests(urls *model.Req) error {

	return nil
}

func (s *ApiServer) CheckDomains(ctx context.Context, req *model.Req) (model.DomainsStatusResponse, error) {
	var resp *api.GetDomainsStatusResponse

	sort.Slice(req.Links, func(i, j int) bool {
		return req.Links[i] < req.Links[j]
	})

	conn, err := NewGrpcConn()
	if err != nil {
		return model.DomainsStatusResponse{}, err
	}

	client := api.NewApiClient(conn)
	resp, err = client.GetDomainsStatus(ctx, &api.GetDomainsRequest{Domains: req.Links})
	if err != nil {
		return model.DomainsStatusResponse{}, err
	}

	ds := make(map[string]bool)

	if len(resp.DomainStatus) == 0 {
		return model.DomainsStatusResponse{}, errors.New("got empty checked urls list")
	}

	maps.Copy(ds, resp.DomainStatus)

	return model.DomainsStatusResponse{
		DomainsStatus: ds,
		LinksNum:      int(resp.LinksNum),
	}, nil

}

func (s *ApiServer) GetReports(ctx context.Context, req *model.GetReports) (model.DomainsStatusResponse, error) {
	return model.DomainsStatusResponse{}, nil
}
