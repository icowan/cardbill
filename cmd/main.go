package main

import (
	"embed"

	"github.com/icowan/cardbill/cmd/service"
)

var (
	//go:embed web
	webFs embed.FS
)

func main() {
	service.WebFs = webFs
	service.Run()
}
