package docker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/eterline/deb-motd/internal/tools"
)

type DockerSimpeCaller struct {
	client *http.Client
}

func NewDockerSimpeCaller(socket string) *DockerSimpeCaller {
	return &DockerSimpeCaller{
		client: tools.NewHttpOverSocketClient(socket),
	}
}

func (dsc *DockerSimpeCaller) callGet(ctx context.Context, endpoint string) ([]byte, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		"http://docker"+endpoint,
		nil,
	)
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
	// dec.DisallowUnknownFields()

	if err := dec.Decode(&value); err != nil {
		var dflt T
		return dflt, fmt.Errorf("parse body: %w", err)
	}

	return value, nil
}

func (dsc *DockerSimpeCaller) Version(ctx context.Context) (VersionDTO, error) {
	data, err := dsc.callGet(ctx, "/version")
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
	data, err := dsc.callGet(ctx, "/images/json")
	if err != nil {
		return nil, fmt.Errorf("get version: %w", err)
	}

	res, err := parseBodyJSON[[]ImageDTO](data)
	if err != nil {
		return nil, fmt.Errorf("get version: %w", err)
	}

	return res, nil
}

func (dsc *DockerSimpeCaller) Conatiners(ctx context.Context) ([]ContainerDTO, error) {
	data, err := dsc.callGet(ctx, "/containers/json")
	if err != nil {
		return nil, fmt.Errorf("get version: %w", err)
	}

	res, err := parseBodyJSON[[]ContainerDTO](data)
	if err != nil {
		return nil, fmt.Errorf("get version: %w", err)
	}

	return res, nil
}

func (dsc *DockerSimpeCaller) Volumes(ctx context.Context) (VolumeListDTO, error) {
	data, err := dsc.callGet(ctx, "/volumes")
	if err != nil {
		return VolumeListDTO{}, fmt.Errorf("get version: %w", err)
	}

	res, err := parseBodyJSON[VolumeListDTO](data)
	if err != nil {
		return VolumeListDTO{}, fmt.Errorf("get version: %w", err)
	}

	return res, nil
}
