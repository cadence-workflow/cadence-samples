package main

import (
	apiv1 "github.com/uber/cadence-idl/go/proto/api/v1"
	"go.uber.org/cadence/.gen/go/cadence/workflowserviceclient"
	"go.uber.org/cadence/activity"
	"go.uber.org/cadence/compatibility"
	"go.uber.org/cadence/worker"
	"go.uber.org/cadence/workflow"
	"go.uber.org/yarpc"
	"go.uber.org/yarpc/transport/grpc"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const (
	HostPort       = "127.0.0.1:7833"
	Domain         = "cadence-samples"
	TaskListName   = "semaphore-sample-worker"
	CadenceService = "cadence-frontend"
)

// RunWorker runs a worker for the semaphore sample until it is interrupted.
func RunWorker() error {
	w, err := worker.NewV2(BuildCadenceClient(), Domain, TaskListName, worker.Options{Logger: BuildLogger()})
	if err != nil {
		return err
	}
	w.RegisterWorkflowWithOptions(AcquireReleaseWorkflow, workflow.RegisterOptions{Name: AcquireReleaseWorkflowName})
	w.RegisterWorkflowWithOptions(AcquireTimeoutWorkflow, workflow.RegisterOptions{Name: AcquireTimeoutWorkflowName})
	w.RegisterWorkflowWithOptions(NotFoundWorkflow, workflow.RegisterOptions{Name: NotFoundWorkflowName})
	w.RegisterWorkflowWithOptions(AutoReleaseWorkflow, workflow.RegisterOptions{Name: AutoReleaseWorkflowName})
	w.RegisterActivityWithOptions(CallAPIActivity, activity.RegisterOptions{Name: CallAPIActivityName})

	return w.Run()
}

func BuildCadenceClient() workflowserviceclient.Interface {
	dispatcher := yarpc.NewDispatcher(yarpc.Config{
		Name: TaskListName,
		Outbounds: yarpc.Outbounds{
			CadenceService: {Unary: grpc.NewTransport().NewSingleOutbound(HostPort)},
		},
	})
	if err := dispatcher.Start(); err != nil {
		panic("Failed to start dispatcher: " + err.Error())
	}

	clientConfig := dispatcher.ClientConfig(CadenceService)
	return compatibility.NewThrift2ProtoAdapter(compatibility.AdapterClients{
		Domain:     apiv1.NewDomainAPIYARPCClient(clientConfig),
		Workflow:   apiv1.NewWorkflowAPIYARPCClient(clientConfig),
		Worker:     apiv1.NewWorkerAPIYARPCClient(clientConfig),
		Visibility: apiv1.NewVisibilityAPIYARPCClient(clientConfig),
		Semaphore:  apiv1.NewSemaphoreAPIYARPCClient(clientConfig),
	})
}

func BuildLogger() *zap.Logger {
	config := zap.NewDevelopmentConfig()
	config.Level.SetLevel(zapcore.InfoLevel)

	logger, err := config.Build()
	if err != nil {
		panic("Failed to setup logger: " + err.Error())
	}
	return logger
}
