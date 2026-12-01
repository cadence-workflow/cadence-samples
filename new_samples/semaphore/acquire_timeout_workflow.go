package main

import (
	"errors"
	"time"

	"go.uber.org/cadence/workflow"
)

const AcquireTimeoutWorkflowName = "cadence_samples.AcquireTimeoutWorkflow"

// AcquireTimeoutWorkflow waits at most acquireTimeout for a token. If none comes in time, Acquire returns
// workflow.ErrSemaphoreTimeout and the workflow skips the API call.
func AcquireTimeoutWorkflow(ctx workflow.Context, acquireTimeout, workDuration time.Duration) (string, error) {
	logger := workflow.GetLogger(ctx)
	sem := workflow.GetSemaphore(ctx, SemaphoreName)
	logger.Info("Waiting for a token")
	err := sem.Acquire(workflow.WithAcquireTimeout(ctx, acquireTimeout))
	if errors.Is(err, workflow.ErrSemaphoreTimeout) {
		logger.Info("Timed out waiting for a token")
		return "timed out", nil
	}
	if err != nil {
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
