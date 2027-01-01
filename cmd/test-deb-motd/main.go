package main

import (
	"fmt"

	"github.com/eterline/deb-motd/internal/tools"
)

func main() {
	fmt.Println(tools.RunnedUserMOTD())
}
