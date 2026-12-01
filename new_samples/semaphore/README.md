# Semaphore Sample

This sample shows Cadence **semaphores**: a block of workflow code that at most N workflows run at
once. A semaphore has a fixed number of tokens. A workflow acquires a token before the block and
releases it after; while no token is free, the next workflow waits.

```go
sem := workflow.GetSemaphore(ctx, "rate-limited-api")
if err := sem.Acquire(ctx); err != nil {
	return "", err
}
defer sem.Release(ctx)

// At most 2 workflows run this at once.
err := workflow.ExecuteActivity(ctx, CallAPIActivity, workDuration).Get(ctx, nil)
```

The sample runs one Cadence cluster with semaphores turned on, plus Cadence Web. It creates a
semaphore, `rate-limited-api`, with 2 tokens. Every workflow guards the same activity,
`CallAPIActivity`, which stands in for a call to an API that allows only 2 callers at once: it
sleeps, and logs when it starts and when it finishes.

* [create_semaphore.go](create_semaphore.go): creating a semaphore with `SemaphoreClient().Create`.
* [acquire_release_workflow.go](acquire_release_workflow.go): `Acquire`, the guarded block, `Release`.
* [acquire_timeout_workflow.go](acquire_timeout_workflow.go): bounding the wait with
  `WithAcquireTimeout`, and handling `ErrSemaphoreTimeout`.
* [not_found_workflow.go](not_found_workflow.go): handling `ErrSemaphoreNotFound`.
* [auto_release_workflow.go](auto_release_workflow.go): a workflow that never calls `Release`;
  closing releases its token.

Without semaphores, the usual way to build this is a lock workflow that other workflows signal to
acquire and release (see [recipes/mutex](../../cmd/samples/recipes/mutex)). That needs a
long-running workflow per lock, and signal handling in every workflow that uses it. A semaphore is
two calls in the workflow, and the server keeps the tokens.

## Prerequisites

* Docker with Docker Compose.
* Go.
* Git.

Semaphores aren't released yet: the server change (cadence-workflow/cadence#8819) and the client
change (cadence-workflow/cadence-go-client#1556) are still in review. Until both are released,
build them from their pull requests.

### Server image

Check out the server pull request in any folder, and build the image that this sample's
[docker-compose.yml](docker-compose.yml) uses:

```bash
git clone https://github.com/cadence-workflow/cadence.git
cd cadence
git fetch origin pull/8819/head:semaphore-server
git checkout semaphore-server
docker build . -t cadence-server:semaphore-auto-setup --build-arg TARGET=auto-setup
```

The build compiles the server, so it takes a while.

### Client

This repo's `go.mod` points `go.uber.org/cadence` at `../cadence-go-client`. Check out the client
pull request there, next to this repo:

```bash
cd <the folder that contains cadence-samples>
git clone https://github.com/cadence-workflow/cadence-go-client.git
cd cadence-go-client
git fetch origin pull/1556/head:semaphore-client
git checkout semaphore-client
```

The two repos sit side by side:

```
cadence-samples/
cadence-go-client/   on the semaphore-client branch
```

Once both changes are released, the sample will use the `master-auto-setup` image and the released
client, and these steps go away.

## Set up

Run all commands from this folder.

### 1. Start the cluster

```bash
docker compose up -d
```

This starts Cadence and Cadence Web at [localhost:8088](http://localhost:8088). Cadence Web doesn't
show semaphore events yet, so this sample reads histories with the CLI. The cluster uses
[dynamicconfig/semaphore.yaml](dynamicconfig/semaphore.yaml), which turns semaphores on for the
`cadence-samples` domain with `system.enableDistributedSemaphore`. They are off by default.

### 2. Register the domain

The sample uses the Cadence CLI inside the server container. It is built from the same code as the
server, so it knows the semaphore events; the released CLI (1.4.5) doesn't know all of them yet.
Define a shortcut for it in your shell:

```bash
alias cadence-cli='docker compose exec cadence cadence --address cadence:7933 --domain cadence-samples'
```

Then register the domain:

```bash
cadence-cli domain register
```

### 3. Start the worker

In a separate terminal, from this folder:

```bash
go run . worker
```

Each log line carries every logger field (domain, task list, workflow type, run ID and more), so the
sample's lines are hard to pick out. To see only the sample's lines, each with its time, workflow ID
and message, run the worker through this filter instead:

```bash
go run . worker 2>&1 | grep --line-buffered -E 'token|API|not found' \
  | awk -F'\t' '{ match($0, /"WorkflowID": "[^"]+"/); split($1, t, "T"); print substr(t[2], 1, 8) "  " substr($0, RSTART + 15, RLENGTH - 16) "  " $4; fflush() }'
```

```
14:18:25  acquire-release-141825-1  Waiting for a token
14:18:25  acquire-release-141825-1  Got a token
14:18:25  acquire-release-141825-1  Calling the API
14:18:35  acquire-release-141825-1  API call finished
```

The filter also hides errors. If a workflow seems stuck, run plain `go run . worker` to see the full
log. Run only one worker at a time; two workers share the tasks, and each log shows only some of
them.

## Scenarios

Each scenario is one or two commands:

* Create the semaphore: `go run . create`
* A token is free: `go run . start --workflow acquire-release`
* The semaphore is full: `go run . start --workflow acquire-release --count 5`
* Wait timeout: `go run . start --workflow acquire-release --count 2 --work 20s`, then
  `go run . start --workflow acquire-timeout --acquire-timeout 5s`
* Semaphore not found: `go run . start --workflow not-found`
* Release on close: `go run . start --workflow auto-release --count 3`
* Release on terminate: `go run . start --workflow acquire-release --count 3 --work 5m`, then
  terminate a holder with the CLI

Each `start` command prints the IDs of the workflows it starts, for example
`acquire-release-133948-1` (the workflow, the start time and a number). To see a workflow's history:

```bash
cadence-cli workflow show --wid <workflow ID>
```

Each workflow that acquires `rate-limited-api` logs these lines in the worker, with its
`WorkflowID`:

* `Waiting for a token`: the workflow called `Acquire`.
* `Got a token`: `Acquire` returned a token. The workflow holds it until it releases it.
* `Calling the API` and `API call finished`: the activity inside the guarded block.
* `Timed out waiting for a token`: `Acquire` gave up at its wait timeout (scenario 4).

`NotFoundWorkflow` logs `Semaphore not found` instead (scenario 5).

A workflow with `Waiting for a token` and no `Got a token` yet is waiting. A workflow with
`Got a token` and no `API call finished` yet holds a token.

Run the scenarios one at a time. Wait until the previous scenario's workflows close, so both tokens
are free, before starting the next. Nothing else needs cleaning up between scenarios. To check,
list the open workflows; an empty list means no workflow holds or waits for a token:

```bash
cadence-cli workflow list --open
```

### 1. Create the semaphore

```bash
go run . create
```

```
Semaphore "rate-limited-api" has 2 tokens
```

Running it again with the same settings succeeds.

### 2. A token is free: granted at once

```bash
go run . start --workflow acquire-release
```

The semaphore is idle, so the server grants a token as part of handling the acquire. In the worker
log, `Got a token` follows `Waiting for a token` at once.

```bash
cadence-cli workflow show --wid acquire-release-<time>-1
```

The history has `SemaphoreAcquired` right after `SemaphoreAcquireInitiated`, then the activity, then
`SemaphoreReleased` and `WorkflowExecutionCompleted`.

### 3. Every token is held: wait, then granted

```bash
go run . start --workflow acquire-release --count 5
```

The first two workflows get their tokens at once, as in scenario 2. The other three find no free
token: the server puts them in a queue, and each one's history stops at `SemaphoreAcquireInitiated`.
When a workflow releases its token, the server grants it to the next one in the queue, and its
`SemaphoreAcquired` follows some seconds after `SemaphoreAcquireInitiated`.

Compare the history of a workflow that got a token at once with one that waited (the worker log
shows which ones waited; usually the first two started get tokens at once):

```bash
cadence-cli workflow show --wid acquire-release-<time>-1
cadence-cli workflow show --wid acquire-release-<time>-5
```

In the worker log, three workflows log `Waiting for a token` with no `Got a token`. Each time one
workflow logs `API call finished`, one waiting workflow logs `Got a token`. At most two workflows
are ever between `Got a token` and `API call finished`, and all five complete in about 30 seconds.

The workflow code is the same in both cases: `Acquire` returns when the token is granted, whether
that is at once or later.

### 4. Wait timeout

Take both tokens for 20 seconds, then right away start a workflow that waits at most 5 seconds:

```bash
go run . start --workflow acquire-release --count 2 --work 20s
go run . start --workflow acquire-timeout --acquire-timeout 5s
```

After 5 seconds, the `AcquireTimeoutWorkflow` logs `Timed out waiting for a token`.

```bash
cadence-cli workflow show --wid acquire-timeout-<time>-1
```

Its history shows `SemaphoreAcquireFailed` with cause `TIMED_OUT`, and no activity. `Acquire`
returns `workflow.ErrSemaphoreTimeout`, and the workflow completes with `"timed out"` without
calling the API. Without `WithAcquireTimeout`, the server's default applies
(5 minutes).

### 5. A semaphore that doesn't exist

```bash
go run . start --workflow not-found
```

```bash
cadence-cli workflow show --wid not-found-<time>-1
```

The history shows `SemaphoreAcquireFailed` with cause `NOT_FOUND`. `Acquire` returns
`workflow.ErrSemaphoreNotFound`, and the workflow completes with `"not found"`.

### 6. Release when the workflow closes

```bash
go run . start --workflow auto-release --count 3
```

`AutoReleaseWorkflow` never calls `Release`. Two workflows get tokens and the third waits. When the
first two complete, the third workflow gets a token.

```bash
cadence-cli workflow show --wid auto-release-<time>-1
cadence-cli workflow show --wid auto-release-<time>-3
```

The first workflow's history ends with `WorkflowExecutionCompleted`, with no `SemaphoreReleased`:
the server frees the token after the workflow closes and writes no event for it. The third
workflow's history shows the token was freed: its `SemaphoreAcquired` comes right after the first
two complete.

A workflow gives its token back however it closes: it completes, fails, is cancelled, times out, is
terminated or continues as new, while holding a token or still waiting for one.

### 7. Release when a workflow is terminated

Start two workflows that hold their tokens for 5 minutes, and a third that waits:

```bash
go run . start --workflow acquire-release --count 3 --work 5m
```

Terminate one of the two workflows that hold a token, the ones that logged `Got a token`:

```bash
cadence-cli workflow terminate --wid <workflow ID> --reason demo
```

The waiting workflow logs `Got a token` within a few seconds.

```bash
cadence-cli workflow show --wid <ID of the terminated workflow>
```

The terminated workflow's history ends with `WorkflowExecutionTerminated`, with no
`SemaphoreReleased`, as in scenario 6. A workflow that is terminated or times out doesn't keep its
token. A worker that crashes doesn't release anything: the workflow keeps running, on another worker
or after a restart, and keeps its token until it releases it or closes.

## Unit tests

In unit tests, the `testsuite` environment grants `Acquire` at once, so workflows that use a
semaphore need no setup.

## Clean up

Stop the worker, then:

```bash
docker compose down
```

## Limits of this sample

* One cluster. Semaphores on global domains, and failover, aren't covered.
* There is no CLI command for semaphores yet, and no API to describe, list or delete one.
