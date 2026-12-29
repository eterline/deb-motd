package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/eterline/deb-motd/internal/config"
	"github.com/eterline/deb-motd/internal/motd"
	"github.com/eterline/deb-motd/internal/tools"
)

var (
	Version     = "dev"
	confSources = []string{
		"/usr/share/deb-motd/metaconf.json",
		"/etc/deb-motd/metaconf.json",
		"./metaconf.json",
	}
)

func main() {
	showVersion := flag.Bool("version", false, "print version")
	noColor := flag.Bool("no-color", false, "disable ANSI colors")
	conf := flag.String("conf", "", "set certain configuration")
	gen := flag.String("gen", "", "generate default config")
	flag.Parse()

	if *gen != "" {
		config.GenerateDebMotdConfig(*gen)
		return
	}

	if *showVersion {
		fmt.Println(Version)
		return
	}

	if *conf != "" {
		tools.SlicePrepend(confSources, *conf)
	}

	cfg := config.InitDebMotdConfig(confSources...)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	info := motd.Collect(ctx, cfg)
	info.Version = Version

	motd.Render(
		cfg, os.Stdout, info,
		motd.RenderOptions{Color: !*noColor && os.Getenv("NO_COLOR") == ""},
	)
}
