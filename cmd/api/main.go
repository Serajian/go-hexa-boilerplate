package main

import (
	"os"

	"github.com/Serajian/go-hexa-boilerplate/internal/bootstrap"
)

// @title BOILER API
// @version 1.0
// @description BOILER API documentation
// @BasePath /api
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description "Bearer", a space, and the token that logging in gave
func main() {
	os.Exit(bootstrap.API())
}
