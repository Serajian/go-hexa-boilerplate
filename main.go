package main

import (
	"boilerplate/config"
	_ "boilerplate/config"
	"boilerplate/pkg/logger"
	"fmt"
)

// TODO:1:change name to yours
// @title			My Kharazmi API
// @version		1.0
// @description	This is the API documentation for my Go project.
// @host			localhost:6060
// @BasePath		/
func main() {
	// Generate Main TraceID for APP
	//traceID := generate.TraceID()

	// Bootstrap the application context
	//ctxRAW := context.Background()
	//ctxWithValue := context.WithValue(ctxRAW, config.TraceIDKey, traceID)
	//ctx, cancel := context.WithCancel(ctxWithValue)
	//defer cancel()

	// Initialize the bootstrap struct
	//appInstance, err := bootstrap.Initialize(ctx)
	//if err != nil {
	//	logger.GetLogger().Panic(&logger.Log{
	//		Event:      "main",
	//		Error:      err,
	//		TraceID:    traceID,
	//		Additional: nil,
	//	})
	//	os.Exit(1)
	//}

	// Setup signal handling
	//signals := make(chan os.Signal, 1)
	//done := make(chan bool, 1)
	//signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)

	// Handle graceful shutdown
	//go appInstance.GracefulShutdown(ctx, signals, done)

	// Start application
	//appInstance.Start(ctx)

	// Wait until GracefulShutdown tells us we're done
	//<-done

	// Cleanup context
	//cancel()

	// Wait for background routines to finish
	//appInstance.Wait()
	//config.AppConfig{}
	cf := config.Get()
	//fmt.Printf("%+v", cf)
	fmt.Println(cf.AppConfig.Port)
	logger.GetLogger().Info(&logger.Log{
		Event:      "main",
		Error:      nil,
		TraceID:    "",
		Additional: nil,
	})
}
