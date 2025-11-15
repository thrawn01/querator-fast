package api_test

import (
	"context"
	"fmt"
	"runtime"
	"testing"
	"time"

	api "github.com/kapetan-io/querator-fast"
	pb "github.com/kapetan-io/querator-fast/proto/v1"
)

type QueueDepthBenchmark struct {
	daemon *api.Daemon
	client api.ClientInterface
}

func NewQueueDepthBenchmark() (*QueueDepthBenchmark, error) {
	ctx := context.Background()
	d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
	if err != nil {
		return nil, err
	}

	return &QueueDepthBenchmark{
		daemon: d,
		client: d.MustClient(),
	}, nil
}

func (qb *QueueDepthBenchmark) PrepopulateQueue(itemCount int, payloadSize PayloadSize) error {
	ctx := context.Background()

	const batchSize = 1000
	batches := (itemCount + batchSize - 1) / batchSize

	for i := 0; i < batches; i++ {
		remaining := itemCount - (i * batchSize)
		if remaining > batchSize {
			remaining = batchSize
		}

		items := GenerateProduceItems(remaining, payloadSize, benchmarkSeed+i)
		var resp pb.QueueProduceResponse
		err := qb.client.QueueProduce(ctx, &pb.QueueProduceRequest{
			QueueName:      "benchmark",
			RequestTimeout: "30s",
			Items:          items,
		}, &resp)
		if err != nil {
			return err
		}
	}

	return nil
}

func (qb *QueueDepthBenchmark) BenchmarkLeaseWithDepth(depth int, batchSize int) BenchmarkMetrics {
	ctx := context.Background()
	const iterations = 100

	collector := NewMetricsCollector()

	for i := 0; i < iterations; i++ {
		start := time.Now()
		var resp pb.QueueLeaseResponse
		err := qb.client.QueueLease(ctx, &pb.QueueLeaseRequest{
			QueueName:      "benchmark",
			ClientId:       "bench-client",
			RequestTimeout: "30s",
			BatchSize:      int32(batchSize),
		}, &resp)
		if err == nil {
			collector.RecordLatency(time.Since(start))
		}
	}

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	return collector.Finalize(OpLease, 1024, batchSize, 1, depth, iterations, iterations*batchSize, memStats)
}

func (qb *QueueDepthBenchmark) BenchmarkCompleteWithDepth(depth int, batchSize int) BenchmarkMetrics {
	ctx := context.Background()
	const iterations = 100

	collector := NewMetricsCollector()

	for i := 0; i < iterations; i++ {
		items := GenerateProduceItems(batchSize, Payload1KB, benchmarkSeed+i)

		var produceResp pb.QueueProduceResponse
		err := qb.client.QueueProduce(ctx, &pb.QueueProduceRequest{
			QueueName:      "benchmark",
			RequestTimeout: "30s",
			Items:          items,
		}, &produceResp)
		if err != nil {
			continue
		}

		var leaseResp pb.QueueLeaseResponse
		err = qb.client.QueueLease(ctx, &pb.QueueLeaseRequest{
			QueueName:      "benchmark",
			ClientId:       "bench-client",
			RequestTimeout: "30s",
			BatchSize:      int32(batchSize),
		}, &leaseResp)
		if err != nil {
			continue
		}

		ids := make([]string, len(leaseResp.Items))
		for j, item := range leaseResp.Items {
			ids[j] = item.Id
		}

		start := time.Now()
		var resp pb.QueueCompleteResponse
		err = qb.client.QueueComplete(ctx, &pb.QueueCompleteRequest{
			QueueName:      leaseResp.QueueName,
			Partition:      leaseResp.Partition,
			RequestTimeout: "30s",
			Ids:            ids,
		}, &resp)
		if err == nil {
			collector.RecordLatency(time.Since(start))
		}
	}

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	return collector.Finalize(OpComplete, 1024, batchSize, 1, depth, iterations, iterations*batchSize, memStats)
}

func (qb *QueueDepthBenchmark) Shutdown() error {
	ctx := context.Background()
	return qb.daemon.Shutdown(ctx)
}

func BenchmarkLeaseWithQueueDepth(b *testing.B) {
	depths := []int{0, 1000, 5000}

	for _, depth := range depths {
		b.Run(fmt.Sprintf("Depth_%d", depth), func(b *testing.B) {
			qb, err := NewQueueDepthBenchmark()
			if err != nil {
				b.Fatal(err)
			}
			defer func() { _ = qb.Shutdown() }()

			if depth > 0 {
				err = qb.PrepopulateQueue(depth, Payload1KB)
				if err != nil {
					b.Fatal(err)
				}
			}

			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				ctx := context.Background()
				var resp pb.QueueLeaseResponse
				err := qb.client.QueueLease(ctx, &pb.QueueLeaseRequest{
					QueueName:      "benchmark",
					ClientId:       "bench-client",
					RequestTimeout: "30s",
					BatchSize:      10,
				}, &resp)
				if err != nil {
					b.Error(err)
				}
			}
		})
	}
}
