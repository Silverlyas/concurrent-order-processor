// Package main is the entry point of the application.
package main

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"

	"TestTask/internal/models"
	"TestTask/internal/processor"
)

func main() {
	workers := 5
	svc := processor.New(workers)
	fmt.Printf("Service started with %d workers\n", workers)

	ctx, cancel := context.WithCancel(context.Background())
	go generateTraffic(ctx, svc)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	sig := <-quit
	fmt.Printf("\nReceived signal: %s. Starting graceful shutdown...\n", sig)

	cancel()

	svc.Shutdown()
	fmt.Println("Service exited properly.")
}

func generateTraffic(ctx context.Context, svc *processor.Service) {
	idCounter := 0
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Traffic generator stopped.")
			return
		default:
			time.Sleep(100 * time.Millisecond)
			idCounter++

			err := svc.Submit(context.Background(), models.Order{
				ID:     idCounter,
				UserID: rand.Intn(10),
				Amount: 10,
			})

			if err != nil {
				fmt.Println("Submit failed (stopping generator):", err)
				return
			}
		}
	}
}
