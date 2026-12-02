package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"go.uber.org/cadence/client"
)

// Workflows maps each --workflow value of the start command to the workflow it starts.
var Workflows = map[string]string{
	"acquire-release": AcquireReleaseWorkflowName,
	"acquire-timeout": AcquireTimeoutWorkflowName,
	"not-found":       NotFoundWorkflowName,
	"auto-release":    AutoReleaseWorkflowName,
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "worker":
		if err := RunWorker(); err != nil {
			fmt.Printf("Worker failed: %v\n", err)
			os.Exit(1)
		}
	case "create":
		createSemaphore()
	case "start":
		startWorkflows(os.Args[2:])
	default:
		fmt.Printf("Unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Usage: go run . <command> [flags]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  worker   Run the worker")
	fmt.Printf("  create   Create the %q semaphore with %d tokens\n", SemaphoreName, SemaphoreCapacity)
	fmt.Println("  start    Start workflows: go run . start --workflow <workflow> [--count N] [--work D] [--acquire-timeout D]")
	fmt.Println()
	fmt.Println("Workflows:")
	fmt.Println("  acquire-release  Acquire, call the API, release")
	fmt.Println("  acquire-timeout  Acquire with a timeout; gives up if no token is granted in time")
	fmt.Println("  not-found        Acquire a semaphore that doesn't exist")
	fmt.Println("  auto-release     Acquire and call the API without releasing; closing releases the token")
}

func workflowNames() string {
	names := make([]string, 0, len(Workflows))
	for name := range Workflows {
		names = append(names, name)
	}
	slices.Sort(names)
	return strings.Join(names, " | ")
}

func startWorkflows(args []string) {
	fs := flag.NewFlagSet("start", flag.ExitOnError)
	workflowFlag := fs.String("workflow", "acquire-release", "workflow to start: "+workflowNames())
	count := fs.Int("count", 1, "number of workflows to start")
	work := fs.Duration("work", 10*time.Second, "how long each API call takes")
	acquireTimeout := fs.Duration("acquire-timeout", 5*time.Second, "how long acquire-timeout waits for a token")
	fs.Parse(args)

	workflowName, ok := Workflows[*workflowFlag]
	if !ok {
		fmt.Printf("Unknown workflow %q, expected one of: %s\n", *workflowFlag, workflowNames())
		os.Exit(1)
	}
	var workflowArgs []interface{}
	switch workflowName {
	case AcquireReleaseWorkflowName, AutoReleaseWorkflowName:
		workflowArgs = []interface{}{*work}
	case AcquireTimeoutWorkflowName:
		workflowArgs = []interface{}{*acquireTimeout, *work}
	}

	cadenceClient := client.NewClient(BuildCadenceClient(), Domain, &client.Options{})
	// Workflow IDs read like acquire-release-133948-1: the workflow, the start time and a number. The time keeps
	// them unique across runs, since a completed workflow's ID can't be reused by default.
	idPrefix := fmt.Sprintf("%s-%s", *workflowFlag, time.Now().Format("150405"))
	for i := 0; i < *count; i++ {
		options := client.StartWorkflowOptions{
			ID:                           fmt.Sprintf("%s-%d", idPrefix, i+1),
			TaskList:                     TaskListName,
			ExecutionStartToCloseTimeout: time.Hour,
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		execution, err := cadenceClient.StartWorkflow(ctx, options, workflowName, workflowArgs...)
		cancel()
		if err != nil {
			fmt.Printf("Failed to start workflow: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Started %s %s\n", workflowName, execution.ID)
	}
}
