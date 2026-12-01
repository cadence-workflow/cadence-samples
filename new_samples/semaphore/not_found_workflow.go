package main

import (
	"errors"

	"go.uber.org/cadence/workflow"
	"go.uber.org/zap"
)

const (
	NotFoundWorkflowName = "cadence_samples.NotFoundWorkflow"
	// MissingSemaphoreName is a semaphore the sample never creates.
	MissingSemaphoreName = "no-such-semaphore"
)

// NotFoundWorkflow acquires a semaphore that doesn't exist. Acquire returns workflow.ErrSemaphoreNotFound.
func NotFoundWorkflow(ctx workflow.Context) (string, error) {
	sem := workflow.GetSemaphore(ctx, MissingSemaphoreName)
	err := sem.Acquire(ctx)
	if errors.Is(err, workflow.ErrSemaphoreNotFound) {
		workflow.GetLogger(ctx).Info("Semaphore not found", zap.String("semaphore", MissingSemaphoreName))
		return "not found", nil
	}
	if err != nil {
		return "", err
	}
	sem.Release(ctx)
	return "acquired", nil
}
