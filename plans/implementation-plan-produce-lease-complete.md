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
- **Protobuf Changes**: `QueueLeaseItem.lease_deadline` is now `google.protobuf.Timestamp`, and `bytes` field is actual bytes type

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
- Storing queue in Queues store (queue exists only in Service struct)

## Implementation Approach

Each service method will follow this pattern:
1. Convert protobuf request to internal types
2. Create batch structure for storage layer
3. Call storage partition method
4. Convert results back to protobuf response
5. Handle errors using `transport` package

We'll use a single hardcoded `QueueInfo` and `PartitionInfo` initialized at service startup, stored only in the Service struct (not persisted to Queues store). All requests are routed to the same partition regardless of `queue_name` in the request.

## Conversion Patterns Reference

### Pattern 1: Protobuf Item → Internal Item (Produce)
```go
// QueueProduceItem has both bytes and utf8 fields (both are strings)
// Per proto comments: bytes takes precedence if set
item := &types.Item{
    Reference: protoItem.Reference,
    Encoding:  protoItem.Encoding,
    Kind:      protoItem.Kind,
}

// Handle payload: bytes takes precedence over utf8
if protoItem.Bytes != "" {
    item.Payload = []byte(protoItem.Bytes)
} else if protoItem.Utf8 != "" {
    item.Payload = []byte(protoItem.Utf8)
}

// Set expire deadline
item.ExpireDeadline = clock.Now().Add(s.queue.ExpireTimeout)
```

### Pattern 2: Internal Item → Protobuf Item (Lease)
```go
// QueueLeaseItem.bytes is actual bytes type
// QueueLeaseItem.lease_deadline is google.protobuf.Timestamp
leaseItem := &pb.QueueLeaseItem{
    Id:            string(item.ID),
    Encoding:      item.Encoding,
    Kind:          item.Kind,
    Reference:     item.Reference,
    Attempts:      int32(item.Attempts),
    LeaseDeadline: timestamppb.New(item.LeaseDeadline),
    Bytes:         item.Payload,
}
```

### Pattern 3: Protobuf IDs → Internal IDs (Complete)
```go
// Convert string IDs to []byte
ids := make([][]byte, len(req.Ids))
for i, id := range req.Ids {
    ids[i] = []byte(id)
}
```

### Pattern 4: Storage Initialization
```go
// Use set.Default to only initialize if not provided
set.Default(&conf.Store, store.NewMemoryPartitionStore(store.Config{}, conf.Log))
set.Default(&conf.Queues, store.NewMemoryQueues(conf.Log))
```

### Pattern 5: Batch Error Checking
```go
// After calling storage method, check the single request we added
if batch.Requests[0].Err != nil {
    return batch.Requests[0].Err
}
```

## Phase 1: Service Initialization & Produce

### Overview
Initialize the service with in-memory storage and implement the produce endpoint to write items to storage.

### Changes Required:

#### 1. Service Configuration - [x]
**File**: `service.go`
**Changes**: Add storage to ServiceConfig and update imports

```go
import (
    "context"
    "log/slog"

    "github.com/duh-rpc/duh.go"
    pb "github.com/kapetan-io/querator-fast/proto/v1"
    "github.com/kapetan-io/querator-fast/internal/store"
    "github.com/kapetan-io/querator-fast/internal/types"
    "github.com/kapetan-io/tackle/clock"
    "github.com/kapetan-io/tackle/set"
    "google.golang.org/protobuf/types/known/timestamppb"
)

type ServiceConfig struct {
    InstanceID string
    Log        *slog.Logger
    Store      *store.MemoryPartitionStore
    Queues     store.Queues
}
```

**Context for implementation:**
- `Store` will hold the partition store instance
- `Queues` will hold the queues metadata store (not used for basic impl)
- Add all necessary imports at the top of the file

#### 2. Service Struct - [x]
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
- `queue`: Hardcoded queue metadata (exists only in memory, not stored)
- `conf`: Service configuration

#### 3. Service Initialization - [x]
**File**: `service.go`
**Changes**: Update NewService function completely

```go
func NewService(conf ServiceConfig) (ServiceInterface, error)
```

**Function responsibilities:**
- Use `set.Default` to initialize stores if not provided:
  ```go
  set.Default(&conf.Log, slog.Default())
  set.Default(&conf.Store, store.NewMemoryPartitionStore(store.Config{}, conf.Log))
  set.Default(&conf.Queues, store.NewMemoryQueues(conf.Log))
  ```
- Create hardcoded `QueueInfo` (exists only in Service struct, NOT stored in Queues):
  ```go
  queue := types.QueueInfo{
      Name:                "default-queue",
      LeaseTimeout:        5 * clock.Minute,
      ExpireTimeout:       10 * clock.Minute,
      MaxAttempts:         3,
      RequestedPartitions: 1,
  }
  ```
- Create `PartitionInfo` for partition 0:
  ```go
  partitionInfo := types.PartitionInfo{
      Queue:        queue,
      StorageName:  "memory",
      PartitionNum: 0,
  }
  ```
- Get partition from store: `partition := conf.Store.Get(partitionInfo)`
- Return initialized Service:
  ```go
  return &Service{
      partition: partition,
      queue:     queue,
      conf:      conf,
  }, nil
  ```

**Pattern reference**: Follow initialization pattern from `daemon.go:49-55` for `set.Default`

#### 4. QueueProduce Implementation - [x]
**File**: `service.go`
**Changes**: Replace stub implementation completely

```go
func (s *Service) QueueProduce(ctx context.Context, req *pb.QueueProduceRequest, resp *pb.QueueProduceResponse) error
```

**Function responsibilities:**
- Convert `req.Items` from protobuf to `[]*types.Item`:
  ```go
  items := make([]*types.Item, len(req.Items))
  for i, protoItem := range req.Items {
      item := &types.Item{
          Reference: protoItem.Reference,
          Encoding:  protoItem.Encoding,
          Kind:      protoItem.Kind,
      }

      // Handle payload: bytes takes precedence over utf8
      if protoItem.Bytes != "" {
          item.Payload = []byte(protoItem.Bytes)
      } else if protoItem.Utf8 != "" {
          item.Payload = []byte(protoItem.Utf8)
      }

      // Set expire deadline
      item.ExpireDeadline = clock.Now().Add(s.queue.ExpireTimeout)

      items[i] = item
  }
  ```
- Create `types.ProduceRequest`:
  ```go
  produceReq := &types.ProduceRequest{
      Items:   items,
      Context: ctx,
      ReadyCh: nil,  // Not needed for synchronous call
  }
  ```
- Create `types.ProduceBatch` and add the request:
  ```go
  batch := types.ProduceBatch{}
  batch.Add(produceReq)
  ```
- Call storage: `err := s.partition.Produce(ctx, batch, clock.Now())`
- Check for errors from batch:
  ```go
  if err != nil {
      return err
  }
  if produceReq.Err != nil {
      return produceReq.Err
  }
  ```
- Set response: `resp.Code = 200`
- Return `nil` on success

**Pattern reference**: See `docs/embedded.go:80-99` for protobuf usage example

**Testing Requirements:**

```go
func TestQueueProduce(t *testing.T)
func TestQueueProduceMultipleItems(t *testing.T)
```

**Test objectives:**
- Verify produce returns 200 status code
- Verify multiple items can be produced in one request
- Verify items are actually stored (confirmed via subsequent lease)

**Test pattern:**
```go
func TestQueueProduce(t *testing.T) {
    ctx := context.Background()
    d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
    require.NoError(t, err)
    defer d.Shutdown(ctx)

    client := d.MustClient()

    var resp pb.QueueProduceResponse
    err = client.QueueProduce(ctx, &pb.QueueProduceRequest{
        QueueName:      "ignored",
        RequestTimeout: "30s",
        Items: []*pb.QueueProduceItem{
            {
                Kind:     "test-item",
                Encoding: "utf8",
                Utf8:     "test payload",
            },
        },
    }, &resp)

    require.NoError(t, err)
    assert.Equal(t, int32(200), resp.Code)
}
```

**Context for implementation:**
- Tests go in `service_test.go` with package `api_test`
- Follow test pattern from `api_test.go:16-35`
- Tests must use HTTP client, not internal methods
- Use `require` for critical assertions, `assert` for value checks

## Phase 2: Lease Implementation

### Overview
Implement the lease endpoint to retrieve items from storage with exclusive access and deadlines.

### Changes Required:

#### 1. QueueLease Implementation - [x]
**File**: `service.go`
**Changes**: Replace stub implementation completely

```go
func (s *Service) QueueLease(ctx context.Context, req *pb.QueueLeaseRequest, resp *pb.QueueLeaseResponse) error
```

**Function responsibilities:**
- Create `types.LeaseRequest`:
  ```go
  leaseReq := &types.LeaseRequest{
      NumRequested: int(req.BatchSize),
      ClientID:     req.ClientId,
      Context:      ctx,
      Items:        make([]*types.Item, 0),
      ReadyCh:      nil,  // Not needed for synchronous call
  }
  ```
- Create `types.LeaseBatch` and add the request:
  ```go
  batch := types.LeaseBatch{}
  batch.Add(leaseReq)
  ```
- Calculate lease deadline:
  ```go
  leaseDeadline := clock.Now().Add(s.queue.LeaseTimeout)
  ```
- Create `store.LeaseOptions`:
  ```go
  opts := store.LeaseOptions{
      LeaseDeadline: leaseDeadline,
  }
  ```
- Call storage: `err := s.partition.Lease(ctx, batch, opts)`
- Check for errors:
  ```go
  if err != nil {
      return err
  }
  if leaseReq.Err != nil {
      return leaseReq.Err
  }
  ```
- Convert leased items to protobuf:
  ```go
  resp.Items = make([]*pb.QueueLeaseItem, len(leaseReq.Items))
  for i, item := range leaseReq.Items {
      resp.Items[i] = &pb.QueueLeaseItem{
          Id:            string(item.ID),
          Encoding:      item.Encoding,
          Kind:          item.Kind,
          Reference:     item.Reference,
          Attempts:      int32(item.Attempts),
          LeaseDeadline: timestamppb.New(item.LeaseDeadline),
          Bytes:         item.Payload,
      }
  }
  ```
- Set response fields:
  ```go
  resp.QueueName = s.queue.Name
  resp.Partition = int32(s.partition.Info().PartitionNum)
  ```
- Return `nil` (empty items array if nothing available is not an error)

**Pattern reference**: See `docs/embedded.go:103-112` for lease request creation

**Context for implementation:**
- `timestamppb.New()` converts `clock.Time` to protobuf Timestamp
- Empty items array is valid response when queue is empty
- `LeaseDeadline` is set by storage based on LeaseOptions
- Partition number comes from partition info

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
- Verify lease_deadline is a valid timestamp in the future

**Test pattern:**
```go
func TestQueueLeaseAfterProduce(t *testing.T) {
    ctx := context.Background()
    d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
    require.NoError(t, err)
    defer d.Shutdown(ctx)

    client := d.MustClient()

    // First produce items
    var produceResp pb.QueueProduceResponse
    err = client.QueueProduce(ctx, &pb.QueueProduceRequest{
        QueueName:      "test",
        RequestTimeout: "30s",
        Items: []*pb.QueueProduceItem{
            {Kind: "test", Encoding: "utf8", Utf8: "payload1"},
            {Kind: "test", Encoding: "utf8", Utf8: "payload2"},
        },
    }, &produceResp)
    require.NoError(t, err)

    // Then lease items
    var leaseResp pb.QueueLeaseResponse
    err = client.QueueLease(ctx, &pb.QueueLeaseRequest{
        QueueName:      "test",
        ClientId:       "test-client",
        RequestTimeout: "30s",
        BatchSize:      10,
    }, &leaseResp)

    require.NoError(t, err)
    assert.Len(t, leaseResp.Items, 2)
    assert.NotEmpty(t, leaseResp.Items[0].Id)
    assert.NotNil(t, leaseResp.Items[0].LeaseDeadline)
    assert.Equal(t, []byte("payload1"), leaseResp.Items[0].Bytes)
}
```

**Context for implementation:**
- Tests go in `service_test.go` with package `api_test`
- Produce items first, then lease them
- Verify all fields are populated correctly
- Use `assert.Len` for slice length checks

## Phase 3: Complete Implementation

### Overview
Implement the complete endpoint to mark leased items as processed and remove them from storage.

### Changes Required:

#### 1. QueueComplete Implementation - [x]
**File**: `service.go`
**Changes**: Replace stub implementation completely

```go
func (s *Service) QueueComplete(ctx context.Context, req *pb.QueueCompleteRequest, resp *pb.QueueCompleteResponse) error
```

**Function responsibilities:**
- Convert `req.Ids` from strings to `[][]byte`:
  ```go
  ids := make([][]byte, len(req.Ids))
  for i, id := range req.Ids {
      ids[i] = []byte(id)
  }
  ```
- Create `types.CompleteRequest`:
  ```go
  completeReq := &types.CompleteRequest{
      Partition: int(req.Partition),
      Ids:       ids,
      Context:   ctx,
      ReadyCh:   nil,  // Not needed for synchronous call
  }
  ```
- Create `types.Batch[types.CompleteRequest]` and add the request:
  ```go
  batch := types.Batch[types.CompleteRequest]{}
  batch.Add(completeReq)
  ```
- Call storage: `err := s.partition.Complete(ctx, batch)`
- Check for errors:
  ```go
  if err != nil {
      return err
  }
  if completeReq.Err != nil {
      return completeReq.Err
  }
  ```
- Set response: `resp.Code = 200`
- Return `nil` on success

**Pattern reference**: See `docs/embedded.go:129-139` for complete request creation

**Context for implementation:**
- IDs must match those returned from lease operation
- Partition number comes from lease response
- Storage removes items on successful complete
- Error in batch request indicates complete failed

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
- Verify all three operations work together end-to-end

**Test pattern:**
```go
func TestFullWorkflow(t *testing.T) {
    ctx := context.Background()
    d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
    require.NoError(t, err)
    defer d.Shutdown(ctx)

    client := d.MustClient()

    // Step 1: Produce items
    var produceResp pb.QueueProduceResponse
    err = client.QueueProduce(ctx, &pb.QueueProduceRequest{
        QueueName:      "test",
        RequestTimeout: "30s",
        Items: []*pb.QueueProduceItem{
            {Kind: "test", Encoding: "utf8", Utf8: "item1"},
            {Kind: "test", Encoding: "utf8", Utf8: "item2"},
        },
    }, &produceResp)
    require.NoError(t, err)
    assert.Equal(t, int32(200), produceResp.Code)

    // Step 2: Lease items
    var leaseResp pb.QueueLeaseResponse
    err = client.QueueLease(ctx, &pb.QueueLeaseRequest{
        QueueName:      "test",
        ClientId:       "test-client",
        RequestTimeout: "30s",
        BatchSize:      10,
    }, &leaseResp)
    require.NoError(t, err)
    require.Len(t, leaseResp.Items, 2)

    // Step 3: Complete items
    ids := make([]string, len(leaseResp.Items))
    for i, item := range leaseResp.Items {
        ids[i] = item.Id
    }

    var completeResp pb.QueueCompleteResponse
    err = client.QueueComplete(ctx, &pb.QueueCompleteRequest{
        QueueName:      leaseResp.QueueName,
        Partition:      leaseResp.Partition,
        RequestTimeout: "30s",
        Ids:            ids,
    }, &completeResp)
    require.NoError(t, err)
    assert.Equal(t, int32(200), completeResp.Code)

    // Step 4: Verify items are gone (lease returns empty)
    var leaseResp2 pb.QueueLeaseResponse
    err = client.QueueLease(ctx, &pb.QueueLeaseRequest{
        QueueName:      "test",
        ClientId:       "test-client-2",
        RequestTimeout: "30s",
        BatchSize:      10,
    }, &leaseResp2)
    require.NoError(t, err)
    assert.Empty(t, leaseResp2.Items)
}
```

**Context for implementation:**
- Test the complete workflow end-to-end
- Verify items disappear after completion
- Use IDs from lease response in complete request
- Use partition from lease response in complete request

## Common Patterns & Best Practices

### Error Handling
- Return errors directly from storage operations
- Check both `err` from storage call and `request.Err` from batch
- Use `transport` package errors for client-facing errors (not needed for basic impl)
- Do not log errors in service layer (let caller handle)

### Type Conversions
- String to []byte: `[]byte(str)`
- []byte to string: `string(bytes)`
- int32 to int: `int(i32)`
- int to int32: `int32(i)`
- clock.Time to Timestamp: `timestamppb.New(t)`

### Batch Operations
- Always create batch struct
- Add single request to batch
- Call storage with batch
- Check request.Err after call

### Time Operations
- Use `clock.Now()` for current time
- Use `clock.Minute`, `clock.Second` for durations
- Calculate deadlines with `Add()`: `clock.Now().Add(duration)`

### Channel Handling
- Set `ReadyCh` to `nil` for synchronous operations
- Do not create unused channels

### Test Structure
- Use `require` for critical assertions (test stops if fails)
- Use `assert` for value checks (test continues if fails)
- Always defer `d.Shutdown(ctx)` after spawning daemon
- Test multiple scenarios: empty queue, single item, multiple items, full workflow

## Validation Commands

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run specific test
go test -v -run TestFullWorkflow

# Run tests in specific package
go test -v ./service_test.go

# Check test coverage
go test -cover ./...

# Expected output for successful tests:
# PASS
# ok      github.com/kapetan-io/querator-fast    0.XXXs
```

## Success Criteria

The implementation is complete when:
1. ✅ All three endpoints (produce, lease, complete) are implemented
2. ✅ Service initializes with in-memory storage
3. ✅ Hardcoded queue exists in Service struct (not stored in Queues)
4. ✅ The full workflow test passes: produce → lease → complete → lease (empty)
5. ✅ Items can be produced, leased, and completed via HTTP API
6. ✅ Tests execute without calling internal/private methods
7. ✅ `go test ./...` passes with no failures
8. ✅ Code follows project guidelines from CLAUDE.md:
   - Tests in `_test` package
   - No abbreviations in variable names
   - Use `require` for critical checks, `assert` for values
   - No explanatory messages in assertions
   - Inline single-use variables

## File Summary

**Files to Modify:**
- `service.go` - Add imports, update ServiceConfig, Service struct, implement all three methods

**Files to Create:**
- `service_test.go` - Create with package `api_test`, add all test functions

**Files NOT Modified:**
- `internal/store/memory.go` - Already complete
- `proto/v1/api.proto` - Already updated
- `daemon.go` - Works as-is
