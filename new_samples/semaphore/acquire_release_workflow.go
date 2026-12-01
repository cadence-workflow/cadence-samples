package main

import (
	"time"

	"go.uber.org/cadence/workflow"
)

const AcquireReleaseWorkflowName = "cadence_samples.AcquireReleaseWorkflow"

// AcquireReleaseWorkflow acquires a token, calls the API, then releases the token. Acquire returns at once if a
// token is free, or waits until one is.
func AcquireReleaseWorkflow(ctx workflow.Context, workDuration time.Duration) (string, error) {
	logger := workflow.GetLogger(ctx)
	sem := workflow.GetSemaphore(ctx, SemaphoreName)
	logger.Info("Waiting for a token")
	if err := sem.Acquire(ctx); err != nil {
		return "", err
	}
	logger.Info("Got a token")
	defer sem.Release(ctx)

	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		ScheduleToStartTimeout: time.Minute,
		StartToCloseTimeout:    workDuration + time.Minute,
	})
	if err := workflow.ExecuteActivity(ctx, CallAPIActivity, workDuration).Get(ctx, nil); err != nil {
		return "", err
	}
	return "done", nil
}
