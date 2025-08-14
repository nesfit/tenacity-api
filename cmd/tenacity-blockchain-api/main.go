package main

import (
	"github.com/nesfit/tenacity-api/internal/cmd"
)

var (
	version string
)

func main() {
	cmd.Version = version
	cmd.Execute()
}
