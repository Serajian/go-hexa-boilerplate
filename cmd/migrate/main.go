package main

import (
	"os"

	"github.com/Serajian/go-hexa-boilerplate/internal/bootstrap"
)

func main() {
	os.Exit(bootstrap.Migrate())
}
