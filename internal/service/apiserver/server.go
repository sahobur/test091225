package service

import (
	"context"
	"errors"
	"maps"
	"sort"
	"test/internal/model"
	api "test/pkg/gen"
	q "test/pkg/queue"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const addr = "localhost:8088"

type ApiServer struct {
	listen     string
	grpcClient api.ApiClient
	queue      q.Queue[model.Req]
}

func NewApiServer(listen string, queue q.Queue[model.Req], grpcClient api.ApiClient) ApiServer {
	return ApiServer{
		listen:     listen,
		queue:      queue,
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

	ds := make(model.DomainsStatus)

	if len(resp.DomainStatus) == 0 {
		return model.DomainsStatusResponse{}, errors.New("got empty checked urls list")
	}

	maps.Copy(ds, resp.DomainStatus)

	return model.DomainsStatusResponse{
		DomainsStatus: ds,
		LinksNum:      int(resp.LinksNum),
	}, nil

}
