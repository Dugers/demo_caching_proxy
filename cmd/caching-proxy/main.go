package main

import (
	"caching_proxy/internal/app"
	"caching_proxy/internal/cli"
	"os"
)

func main() {
	app := app.New()
	cmd := cli.New(app)
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
