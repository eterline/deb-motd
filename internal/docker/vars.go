package docker

const (
	DOCKER_ENDPOINT_VERSION    = "http://docker/version"
	DOCKER_ENDPOINT_INFO       = "http://docker/info"
	DOCKER_ENDPOINT_CONTAINERS = "http://docker/containers/json?all=true"
	DOCKER_ENDPOINT_IMAGES     = "http://docker/images/json"
	DOCKER_ENDPOINT_VOLUMES    = "http://docker/volumes"
)
