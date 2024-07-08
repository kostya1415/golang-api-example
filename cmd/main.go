package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	fmt.Println("Welcome to Coupons API!")

	quit := make(chan os.Signal)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	<-quit

	fmt.Println()
	fmt.Println("Coupons API shutting down")

	fmt.Println("Goodbye!")
}
