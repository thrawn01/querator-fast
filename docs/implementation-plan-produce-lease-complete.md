# Produce/Lease/Complete Implementation Plan

## Overview

This plan implements the basic produce, lease, and complete operations for Querator using a single hardcoded queue with one partition. The implementation focuses on the happy path with minimal validation to establish a baseline for performance benchmarking.

## Current State Analysis

### What Exists:
- Service scaffolding with method stubs in `service.go:26-41`
- Complete in-memory storage implementation in `internal/store/memory.go`
- Storage interfaces defined in `internal/store/store.go:54-135`
- Protobuf definitions in `proto/v1/api.proto`
- Internal type structures in `internal/types/`
- Error handling patterns in `transport/errors.go`
- Working example in `docs/embedded.go:59-141`

### Key Discoveries:
- **Storage Pattern**: `MemoryPartition` implements all necessary operations (Produce, Lease, Complete) at `internal/store/memory.go:33-132`
- **Batch Processing**: Storage expects batch structures (`types.ProduceBatch`, `types.LeaseBatch`, etc.) defined in `internal/types/batch.go`
- **Time Handling**: Use `clock` package from `github.com/kapetan-io/tackle/clock` which mimics standard `time` package
- **Error Convention**: Use `transport` package errors following ADR 0006 format: `<const message>; <details>`
- **Partition Strategy**: Per ADR 0019, use opportunistic distribution (for future; we'll use single partition)

## Desired End State

A working implementation where:
1. Clients can produce items via `/v1/queue.produce`
2. Clients can lease items via `/v1/queue.lease`
3. Clients can complete items via `/v1/queue.complete`
4. All operations work with a single hardcoded queue/partition
5. Storage operations succeed in the happy path
6. Basic functional tests validate the complete workflow via HTTP

**Validation**: Run `go test ./...` - all tests should pass, demonstrating produce → lease → complete workflow.

## What We're NOT Doing

- Multiple queues or partitions
- Queue management endpoints (create, list, delete, etc.)
- Scheduled items (enqueue_at field)
- Dead letter queue handling
- Retry/dead item functionality
- Comprehensive validation and error handling
- Timeout handling beyond basic checks
- Partition selection logic (always use partition 0)
- Storage lifecycle management

## Implementation Approach

Each service method will follow this pattern:
1. Convert protobuf request to internal types
2. Create batch structure for storage layer
3. Call storage partition method
4. Convert results back to protobuf response
5. Handle errors using `transport` package

We'll use a single hardcoded `QueueInfo` and `PartitionInfo` initialized at service startup, with all requests routed to the same partition regardless of the `queue_name` in the request.

## Phase 1: Service Initialization & Produce

### Overview
Initialize the service with in-memory storage and implement the produce endpoint to write items to storage.

### Changes Required:

#### 1. Service Configuration
**File**: `service.go`
**Changes**: Add storage to ServiceConfig

```go
type ServiceConfig struct {
	InstanceID string
	Log        *slog.Logger
	Store      *store.MemoryPartitionStore
	Queues     store.Queues
}
```

**Context for implementation:**
- `Store` will hold the partition store instance
- `Queues` will hold the queues metadata store
- Follow pattern from `docs/embedded.go:36`

#### 2. Service Struct
**File**: `service.go`
**Changes**: Add fields to Service struct

```go
type Service struct {
	partition store.Partition
	queue     types.QueueInfo
	conf      ServiceConfig
}
```

**Field responsibilities:**
- `partition`: The single partition instance for all operations
- `queue`: Hardcoded queue metadata with default timeouts
- `conf`: Service configuration

#### 3. Service Initialization
**File**: `service.go`
**Changes**: Update NewService function

```go
func NewService(conf ServiceConfig) (ServiceInterface, error)
```

**Function responsibilities:**
- Initialize in-memory stores if not provided in config
- Create hardcoded `QueueInfo` with:
  - Name: "default-queue"
  - LeaseTimeout: 5 minutes
  - ExpireTimeout: 10 minutes
  - MaxAttempts: 3
  - RequestedPartitions: 1
- Create `PartitionInfo` for partition 0
- Get partition from store using `Store.Get(partitionInfo)`
- Validate configuration
- Return initialized Service

**Pattern reference**: Follow initialization from `internal/store/memory.go:696-704`

#### 4. QueueProduce Implementation
**File**: `service.go`
**Changes**: Implement QueueProduce method

```go
func (s *Service) QueueProduce(ctx context.Context, req *pb.QueueProduceRequest, resp *pb.QueueProduceResponse) error
```

**Function responsibilities:**
- Convert `req.Items` from protobuf to `[]*types.Item`
  - Handle both `Bytes` and `Utf8` fields (Bytes takes precedence)
  - Set `Encoding`, `Kind`, `Reference` from request
  - Initialize `ExpireDeadline` using queue's ExpireTimeout
- Create `types.ProduceRequest` with converted items
- Create `types.ProduceBatch` and add the request
- Call `s.partition.Produce(ctx, batch, clock.Now())`
- Set response `Code` to 200 on success
- Return errors using `transport.NewRequestFailed` or `transport.NewInvalidOption`

**Pattern reference**: See `docs/embedded.go:80-99` for protobuf → types conversion

#### 5. Helper Functions (if needed)
**File**: `service.go`

```go
func protoItemToInternal(item *pb.QueueProduceItem, expireDeadline clock.Time) *types.Item
```

**Function responsibilities:**
- Convert single protobuf item to internal Item
- Handle bytes vs utf8 field precedence
- Set expire deadline

**Testing Requirements:**

```go
func TestQueueProduce(t *testing.T)
func TestQueueProduceMultipleItems(t *testing.T)
```

**Test objectives:**
- Verify produce returns 200 status code
- Verify multiple items can be produced
- Verify items are stored (via subsequent lease)

**Context for implementation:**
- Use pattern from `api_test.go:16-35`
- Tests must use HTTP client, not internal methods
- Create daemon, get client, make requests, verify responses

## Phase 2: Lease Implementation

### Overview
Implement the lease endpoint to retrieve items from storage with exclusive access and deadlines.

### Changes Required:

#### 1. QueueLease Implementation
**File**: `service.go`
**Changes**: Implement QueueLease method

```go
func (s *Service) QueueLease(ctx context.Context, req *pb.QueueLeaseRequest, resp *pb.QueueLeaseResponse) error
```

**Function responsibilities:**
- Create `types.LeaseRequest`:
  - Set `NumRequested` from `req.BatchSize`
  - Set `ClientID` from `req.ClientId`
  - Set `Context` to the method's ctx
  - Initialize `Items` slice
  - Set `ReadyCh` (may not be needed for synchronous call)
- Create `types.LeaseBatch` and add the request
- Calculate lease deadline: `clock.Now().Add(s.queue.LeaseTimeout)`
- Create `store.LeaseOptions` with LeaseDeadline
- Call `s.partition.Lease(ctx, batch, opts)`
- Convert leased items from internal types to protobuf:
  - Set `Id`, `Encoding`, `Kind`, `Reference`, `Attempts`
  - Set `LeaseDeadline` timestamp
  - Set `Bytes` field with payload
- Set `resp.QueueName` and `resp.Partition`
- Return empty items array if nothing available (not an error)

**Pattern reference**: See `docs/embedded.go:103-112` for lease request creation

**Context for implementation:**
- Follow conversion pattern from `internal/types/items.go:96-108` (ToProto)
- Use `store.LeaseOptions` from `internal/store/store.go:25-28`
- Items slice allocation at `internal/types/batch.go:96-135` shows iterator pattern

#### 2. Helper Functions
**File**: `service.go`

```go
func internalItemToProtoLease(item *types.Item) *pb.QueueLeaseItem
```

**Function responsibilities:**
- Convert internal Item to protobuf QueueLeaseItem
- Format lease_deadline as timestamp string
- Copy all relevant fields

**Testing Requirements:**

```go
func TestQueueLease(t *testing.T)
func TestQueueLeaseAfterProduce(t *testing.T)
func TestQueueLeaseEmpty(t *testing.T)
```

**Test objectives:**
- Verify lease returns items after produce
- Verify lease returns empty array when queue is empty
- Verify leased items have correct fields (id, deadline, payload)
- Verify lease_deadline is in the future

**Context for implementation:**
- Follow test pattern from `api_test.go`
- Produce items first, then lease them
- Verify response structure matches protobuf definition

## Phase 3: Complete Implementation

### Overview
Implement the complete endpoint to mark leased items as processed and remove them from storage.

### Changes Required:

#### 1. QueueComplete Implementation
**File**: `service.go`
**Changes**: Implement QueueComplete method

```go
func (s *Service) QueueComplete(ctx context.Context, req *pb.QueueCompleteRequest, resp *pb.QueueCompleteResponse) error
```

**Function responsibilities:**
- Convert `req.Ids` from strings to `[][]byte`
- Create `types.CompleteRequest`:
  - Set `Partition` from `req.Partition`
  - Set `Ids` from converted IDs
  - Set `Context` to the method's ctx
  - Set `ReadyCh` (may not be needed)
- Create `types.Batch[types.CompleteRequest]` and add the request
- Call `s.partition.Complete(ctx, batch)`
- Check `req.Err` from batch for any errors
- Set `resp.Code` to 200 on success
- Return errors if complete failed

**Pattern reference**: See `docs/embedded.go:129-139` for complete request creation

**Context for implementation:**
- Follow batch pattern from `internal/types/batch.go:4-27`
- Error checking pattern from `internal/store/memory.go:96-132`
- IDs must match those returned from lease

**Testing Requirements:**

```go
func TestQueueComplete(t *testing.T)
func TestFullWorkflow(t *testing.T)
func TestCompleteRemovesItems(t *testing.T)
```

**Test objectives:**
- Verify complete returns 200 status code
- Verify full workflow: produce → lease → complete
- Verify items are removed after complete (subsequent lease returns empty)
- Verify completing with valid IDs succeeds

**Context for implementation:**
- Test complete workflow end-to-end
- Verify items disappear after completion
- Use multiple items to test batch behavior

## Validation Commands

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run specific test
go test -v -run TestFullWorkflow

# Check test coverage
go test -cover ./...
```

## Success Criteria

The implementation is complete when:
1. All three endpoints (produce, lease, complete) are implemented
2. The full workflow test passes: produce → lease → complete → lease (empty)
3. Items can be produced, leased, and completed via HTTP API
4. Tests execute without calling internal/private methods
5. `go test ./...` passes with no failures
6. Code follows project guidelines from CLAUDE.md
