package docker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/eterline/deb-motd/internal/tools"
)

type DockerSimpeCaller struct {
	client *http.Client
}

func NewDockerSimpleCaller(socket string) (*DockerSimpeCaller, error) {
	client, err := tools.NewHttpOverSocketClient(
		socket,
		tools.WithDialTimeout(time.Millisecond*500),
		tools.WithTimeout(time.Millisecond*500),
	)
	if err != nil {
		return nil, fmt.Errorf("failed create docker socket client: %w", err)
	}

	return &DockerSimpeCaller{
		client: client,
	}, nil
}

func (dsc *DockerSimpeCaller) get(ctx context.Context, endpoint string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	resp, err := dsc.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("docker API: %s", resp.Status)
	}

	return io.ReadAll(resp.Body)
}

func parseBodyJSON[T any](data []byte) (value T, err error) {
	dec := json.NewDecoder(bytes.NewReader(data))

	if err := dec.Decode(&value); err != nil {
		var dflt T
		return dflt, fmt.Errorf("parse body: %w", err)
	}

	return value, nil
}

func (dsc *DockerSimpeCaller) Version(ctx context.Context) (VersionDTO, error) {
	data, err := dsc.get(ctx, DOCKER_ENDPOINT_VERSION)
	if err != nil {
		return VersionDTO{}, fmt.Errorf("get version: %w", err)
	}

	res, err := parseBodyJSON[VersionDTO](data)
	if err != nil {
		return VersionDTO{}, fmt.Errorf("get version: %w", err)
	}

	return res, nil
}

func (dsc *DockerSimpeCaller) Images(ctx context.Context) ([]ImageDTO, error) {
	data, err := dsc.get(ctx, DOCKER_ENDPOINT_IMAGES)
	if err != nil {
		return nil, fmt.Errorf("get images: %w", err)
	}

	res, err := parseBodyJSON[[]ImageDTO](data)
	if err != nil {
		return nil, fmt.Errorf("get images: %w", err)
	}

	return res, nil
}

func (dsc *DockerSimpeCaller) Conatiners(ctx context.Context) ([]ContainerDTO, error) {
	data, err := dsc.get(ctx, DOCKER_ENDPOINT_CONTAINERS)
	if err != nil {
		return nil, fmt.Errorf("get containers: %w", err)
	}

	res, err := parseBodyJSON[[]ContainerDTO](data)
	if err != nil {
		return nil, fmt.Errorf("get containers: %w", err)
	}

	return res, nil
}

func (dsc *DockerSimpeCaller) Volumes(ctx context.Context) (VolumeListDTO, error) {
	data, err := dsc.get(ctx, DOCKER_ENDPOINT_VOLUMES)
	if err != nil {
		return VolumeListDTO{}, fmt.Errorf("get volumes: %w", err)
	}

	res, err := parseBodyJSON[VolumeListDTO](data)
	if err != nil {
		return VolumeListDTO{}, fmt.Errorf("get volumes: %w", err)
	}

	return res, nil
}
