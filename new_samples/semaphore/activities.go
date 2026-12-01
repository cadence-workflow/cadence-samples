package main

import (
	"context"
	"time"

	"go.uber.org/cadence/activity"
)

const CallAPIActivityName = "cadence_samples.CallAPIActivity"

// CallAPIActivity simulates a call to an API that allows only a few callers at once.
func CallAPIActivity(ctx context.Context, workDuration time.Duration) error {
	logger := activity.GetLogger(ctx)
	logger.Info("Calling the API")
	defer logger.Info("API call finished")

	select {
	case <-time.After(workDuration):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
