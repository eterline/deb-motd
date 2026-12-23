package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/eterline/deb-motd/internal/motd"
)

var (
	Version = "dev"
)

func main() {
	showVersion := flag.Bool("version", false, "print version")
	noColor := flag.Bool("no-color", false, "disable ANSI colors")
	flag.Parse()

	if *showVersion {
		fmt.Println(Version)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	info := motd.Collect(ctx)
	info.Version = Version
	motd.Render(os.Stdout, info, motd.RenderOptions{Color: !*noColor && os.Getenv("NO_COLOR") == ""})
}
