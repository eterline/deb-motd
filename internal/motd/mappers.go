package motd

import (
	"strings"

	"github.com/eterline/deb-motd/internal/docker"
)

func BuildDockerInfo(version docker.VersionDTO, containers []docker.ContainerDTO, images []docker.ImageDTO, volumes docker.VolumeListDTO) *DockerInfo {
	info := &DockerInfo{
		Version:       version.Version,
		APIVersion:    version.APIVersion,
		KernelVersion: version.KernelVersion,
		Running:       collectRunningContainers(containers),
		Images:        len(images),
		Volumes:       len(volumes.Volumes),
	}

	for _, container := range containers {
		info.Containers.Total++

		switch container.State {
		case "running":
			info.Containers.Running++
		case "paused":
			info.Containers.Paused++
		default:
			info.Containers.Stopped++
		}
	}

	return info
}

func collectRunningContainers(containers []docker.ContainerDTO) []DockerContainerInfo {
	var result []DockerContainerInfo

	for _, container := range containers {
		name := strings.TrimPrefix(container.Names[0], "/")

		id := container.ID
		if len(id) > 12 {
			id = id[:12]
		}

		result = append(result, DockerContainerInfo{
			Name:  name,
			ID:    id,
			State: container.State,
		})
	}

	return result
}
