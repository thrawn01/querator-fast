package api_test

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"testing"
	"time"

	api "github.com/kapetan-io/querator-fast"
	pb "github.com/kapetan-io/querator-fast/proto/v1"
)

type ConcurrentBenchmark struct {
	daemon      *api.Daemon
	clients     []api.ClientInterface
	concurrency int
}

func NewConcurrentBenchmark(concurrency int) (*ConcurrentBenchmark, error) {
	ctx := context.Background()
	d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
	if err != nil {
		return nil, err
	}

	addr := d.Listener.Addr().String()
	clients := make([]api.ClientInterface, concurrency)
	for i := 0; i < concurrency; i++ {
		clients[i], err = api.NewClient(api.WithNoTLS(addr))
		if err != nil {
			return nil, err
		}
	}

	return &ConcurrentBenchmark{
		daemon:      d,
		clients:     clients,
		concurrency: concurrency,
	}, nil
}

func (cb *ConcurrentBenchmark) RunConcurrentProduce(payloadSize PayloadSize, batchSize, iterations int) BenchmarkMetrics {
	ctx := context.Background()

	collectors := make([]*MetricsCollector, cb.concurrency)
	for i := 0; i < cb.concurrency; i++ {
		collectors[i] = NewMetricsCollector()
	}

	var wg sync.WaitGroup
	wg.Add(cb.concurrency)

	for i := 0; i < cb.concurrency; i++ {
		go func(clientIdx int) {
			defer wg.Done()
			client := cb.clients[clientIdx]
			collector := collectors[clientIdx]
			items := GenerateProduceItems(batchSize, payloadSize, benchmarkSeed+clientIdx)

			for j := 0; j < iterations; j++ {
				start := time.Now()
				var resp pb.QueueProduceResponse
				err := client.QueueProduce(ctx, &pb.QueueProduceRequest{
					QueueName:      "benchmark",
					RequestTimeout: "30s",
					Items:          items,
				}, &resp)
				if err == nil {
					collector.RecordLatency(time.Since(start))
				}
			}
		}(i)
	}

	wg.Wait()

	allLatencies := []int64{}
	for _, c := range collectors {
		allLatencies = append(allLatencies, c.latencies...)
	}

	combined := &MetricsCollector{
		latencies: allLatencies,
		startTime: collectors[0].startTime,
	}

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	return combined.Finalize(OpProduce, int(payloadSize), batchSize, cb.concurrency, 0, cb.concurrency*iterations, cb.concurrency*iterations*batchSize, memStats)
}

func (cb *ConcurrentBenchmark) RunConcurrentLease(batchSize, iterations int) BenchmarkMetrics {
	ctx := context.Background()

	collectors := make([]*MetricsCollector, cb.concurrency)
	for i := 0; i < cb.concurrency; i++ {
		collectors[i] = NewMetricsCollector()
	}

	var wg sync.WaitGroup
	wg.Add(cb.concurrency)

	for i := 0; i < cb.concurrency; i++ {
		go func(clientIdx int) {
			defer wg.Done()
			client := cb.clients[clientIdx]
			collector := collectors[clientIdx]

			for j := 0; j < iterations; j++ {
				start := time.Now()
				var resp pb.QueueLeaseResponse
				err := client.QueueLease(ctx, &pb.QueueLeaseRequest{
					QueueName:      "benchmark",
					ClientId:       fmt.Sprintf("bench-client-%d", clientIdx),
					RequestTimeout: "30s",
					BatchSize:      int32(batchSize),
				}, &resp)
				if err == nil {
					collector.RecordLatency(time.Since(start))
				}
			}
		}(i)
	}

	wg.Wait()

	allLatencies := []int64{}
	for _, c := range collectors {
		allLatencies = append(allLatencies, c.latencies...)
	}

	combined := &MetricsCollector{
		latencies: allLatencies,
		startTime: collectors[0].startTime,
	}

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	return combined.Finalize(OpLease, 1024, batchSize, cb.concurrency, 0, cb.concurrency*iterations, cb.concurrency*iterations*batchSize, memStats)
}

func (cb *ConcurrentBenchmark) RunConcurrentComplete(batchSize, iterations int) BenchmarkMetrics {
	ctx := context.Background()

	collectors := make([]*MetricsCollector, cb.concurrency)
	for i := 0; i < cb.concurrency; i++ {
		collectors[i] = NewMetricsCollector()
	}

	var wg sync.WaitGroup
	wg.Add(cb.concurrency)

	for i := 0; i < cb.concurrency; i++ {
		go func(clientIdx int) {
			defer wg.Done()
			client := cb.clients[clientIdx]
			collector := collectors[clientIdx]

			for j := 0; j < iterations; j++ {
				items := GenerateProduceItems(batchSize, Payload1KB, benchmarkSeed+clientIdx*1000+j)

				var produceResp pb.QueueProduceResponse
				err := client.QueueProduce(ctx, &pb.QueueProduceRequest{
					QueueName:      "benchmark",
					RequestTimeout: "30s",
					Items:          items,
				}, &produceResp)
				if err != nil {
					continue
				}

				var leaseResp pb.QueueLeaseResponse
				err = client.QueueLease(ctx, &pb.QueueLeaseRequest{
					QueueName:      "benchmark",
					ClientId:       fmt.Sprintf("bench-client-%d", clientIdx),
					RequestTimeout: "30s",
					BatchSize:      int32(batchSize),
				}, &leaseResp)
				if err != nil {
					continue
				}

				ids := make([]string, len(leaseResp.Items))
				for k, item := range leaseResp.Items {
					ids[k] = item.Id
				}

				start := time.Now()
				var resp pb.QueueCompleteResponse
				err = client.QueueComplete(ctx, &pb.QueueCompleteRequest{
					QueueName:      leaseResp.QueueName,
					Partition:      leaseResp.Partition,
					RequestTimeout: "30s",
					Ids:            ids,
				}, &resp)
				if err == nil {
					collector.RecordLatency(time.Since(start))
				}
			}
		}(i)
	}

	wg.Wait()

	allLatencies := []int64{}
	for _, c := range collectors {
		allLatencies = append(allLatencies, c.latencies...)
	}

	combined := &MetricsCollector{
		latencies: allLatencies,
		startTime: collectors[0].startTime,
	}

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	return combined.Finalize(OpComplete, 1024, batchSize, cb.concurrency, 0, cb.concurrency*iterations, cb.concurrency*iterations*batchSize, memStats)
}

func (cb *ConcurrentBenchmark) Shutdown() error {
	ctx := context.Background()
	return cb.daemon.Shutdown(ctx)
}

func BenchmarkConcurrencyScaling(b *testing.B) {
	concurrencyLevels := []int{1, 2, 4, runtime.NumCPU()}

	for _, concurrency := range concurrencyLevels {
		b.Run(fmt.Sprintf("Concurrency_%d", concurrency), func(b *testing.B) {
			cb, err := NewConcurrentBenchmark(concurrency)
			if err != nil {
				b.Fatal(err)
			}
			defer cb.Shutdown()

			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				b.StopTimer()
				items := GenerateProduceItems(10, Payload1KB, benchmarkSeed+i)
				b.StartTimer()

				ctx := context.Background()
				var wg sync.WaitGroup
				wg.Add(concurrency)

				for j := 0; j < concurrency; j++ {
					go func(clientIdx int) {
						defer wg.Done()
						client := cb.clients[clientIdx]

						var resp pb.QueueProduceResponse
						_ = client.QueueProduce(ctx, &pb.QueueProduceRequest{
							QueueName:      "benchmark",
							RequestTimeout: "30s",
							Items:          items,
						}, &resp)
					}(j)
				}

				wg.Wait()
			}
		})
	}
}
