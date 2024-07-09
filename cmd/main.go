package main

import (
	"coupons/coupons/config"
	"coupons/coupons/log"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	fmt.Println("Welcome to Coupons API!")

	logger := log.NewLogger()
	_, err := config.NewConfig()

	if err != nil {
		logger.Error().Err(err).Msg("")
	}

	// todo

	quit := make(chan os.Signal)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	<-quit

	fmt.Println()
	fmt.Println("Coupons API shutting down")

	fmt.Println("Goodbye!")
}
