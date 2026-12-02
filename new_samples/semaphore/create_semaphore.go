package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"go.uber.org/cadence/client"
)

const (
	SemaphoreName     = "rate-limited-api"
	SemaphoreCapacity = 2
)

// createSemaphore creates the semaphore. Running it again with the same settings succeeds.
func createSemaphore() {
	semaphoreClient := client.NewClient(BuildCadenceClient(), Domain, &client.Options{}).SemaphoreClient()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	semaphore, err := semaphoreClient.Create(ctx, &client.CreateSemaphoreRequest{
		SemaphoreName: SemaphoreName,
		Capacity:      SemaphoreCapacity,
	})
	if err != nil {
		fmt.Printf("Failed to create semaphore: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Semaphore %q has %d tokens\n", semaphore.SemaphoreName, semaphore.Capacity)
}
