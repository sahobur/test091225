package grpcservice

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"test/internal/model"
	api "test/pkg/gen"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var ErrFileNotExist = errors.New("file not found")

type checkerService struct {
	api.UnimplementedApiServer
	Data            respMap
	storageFilePath string
}

func NewCheckerService(path string) *checkerService {
	return &checkerService{
		Data: respMap{
			m: make(map[string]bool),
		},
		storageFilePath: path,
	}
}

type respMap struct {
	mu        sync.Mutex
	m         map[string]bool
	Responses []model.DomainsStatusResponse
	index     int
}

func (c *checkerService) GetDomainsStatus(ctx context.Context, req *api.GetDomainsRequest) (
	*api.GetDomainsStatusResponse, error) {

	if len(req.Domains) == 0 {
		return &api.GetDomainsStatusResponse{}, status.Error(codes.InvalidArgument, "domains list is empty")
	}

	wg := sync.WaitGroup{}

	for _, u := range req.Domains { //TODO: make results persistent
		wg.Go(func() {
			if checkUrl(u) {
				slog.Info("check domain", slog.String("url", u), slog.String("status", "is ok"))
				c.Data.mu.Lock()
				c.Data.m[u] = true
				c.Data.mu.Unlock()
			} else {
				slog.Info("check domain", slog.String("url", u), slog.String("status", "is not ok"))
				c.Data.mu.Lock()
				c.Data.m[u] = false
				c.Data.mu.Unlock()
			}
		})
	}

	wg.Wait()

	c.Data.mu.Lock()
	defer c.Data.mu.Unlock()

	c.Data.index++
	c.Data.Responses = append(c.Data.Responses, model.DomainsStatusResponse{
		DomainsStatus: c.Data.m,
		LinksNum:      c.Data.index,
	})

	// fmt.Printf("---------------------------------------\n%+v\n", Responses)
	return &api.GetDomainsStatusResponse{
		DomainStatus: c.Data.m,
		LinksNum:     int32(c.Data.index),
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

func (c *checkerService) LoadFromFile() ([]model.DomainsStatusResponse, error) {
	if !FileExists(c.storageFilePath) {
		return []model.DomainsStatusResponse{}, ErrFileNotExist
	}

	file, err := os.ReadFile(c.storageFilePath)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(file, &c.Data.Responses)
	if err != nil {
		return nil, err
	}
	c.Data.index = len(c.Data.Responses)
	return c.Data.Responses, nil
}
func (c *checkerService) SaveToFile(ds []model.DomainsStatusResponse) error {
	data, err := json.Marshal(ds)
	if err != nil {
		return err
	}
	err = saveData(c.storageFilePath, data, 0644)
	if err != nil {
		return err
	}
	return nil
}

func saveData(filePath string, data []byte, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return err
	}

	file, err := os.OpenFile(filePath, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, perm)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.Write(data)
	return err
}

func FileExists(filePath string) bool {
	info, err := os.Stat(filePath)
	if os.IsNotExist(err) {
		return false
	}

	return !info.IsDir()
}
