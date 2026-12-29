package main

import (
	"context"
	"fmt"

	"github.com/eterline/deb-motd/internal/docker"
)

func main() {
	client := docker.NewDockerSimpeCaller("/var/run/docker.sock")

	{
		data, err := client.Conatiners(context.Background())
		fmt.Println(err)
		fmt.Println(data)
	}

	{
		data, err := client.Volumes(context.Background())
		fmt.Println(err)
		fmt.Println(data)
	}

}
