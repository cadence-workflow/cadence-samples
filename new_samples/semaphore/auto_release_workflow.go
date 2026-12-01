package main

import (
	"time"

	"go.uber.org/cadence/workflow"
)

const AutoReleaseWorkflowName = "cadence_samples.AutoReleaseWorkflow"

// AutoReleaseWorkflow acquires a token and calls the API, but never calls Release. The server releases the token
// when the workflow closes.
func AutoReleaseWorkflow(ctx workflow.Context, workDuration time.Duration) (string, error) {
	logger := workflow.GetLogger(ctx)
	sem := workflow.GetSemaphore(ctx, SemaphoreName)
	logger.Info("Waiting for a token")
	if err := sem.Acquire(ctx); err != nil {
		return "", err
	}
	logger.Info("Got a token")

	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		ScheduleToStartTimeout: time.Minute,
		StartToCloseTimeout:    workDuration + time.Minute,
	})
	if err := workflow.ExecuteActivity(ctx, CallAPIActivity, workDuration).Get(ctx, nil); err != nil {
		return "", err
	}
	return "done", nil
}
