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

type WorkflowBenchmark struct {
	daemon *api.Daemon
	client api.ClientInterface
}

func NewWorkflowBenchmark() (*WorkflowBenchmark, error) {
	ctx := context.Background()
	d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
	if err != nil {
		return nil, err
	}

	return &WorkflowBenchmark{
		daemon: d,
		client: d.MustClient(),
	}, nil
}

type WorkflowLatency struct {
	ProduceNs  int64
	LeaseNs    int64
	CompleteNs int64
	TotalNs    int64
}

func (wl *WorkflowLatency) CalculateBreakdown() (producePercent, leasePercent, completePercent float64) {
	if wl.TotalNs == 0 {
		return 0, 0, 0
	}

	total := float64(wl.TotalNs)
	producePercent = (float64(wl.ProduceNs) / total) * 100
	leasePercent = (float64(wl.LeaseNs) / total) * 100
	completePercent = (float64(wl.CompleteNs) / total) * 100

	return producePercent, leasePercent, completePercent
}

func (wb *WorkflowBenchmark) RunCompleteWorkflow(payloadSize PayloadSize, batchSize, iterations int) BenchmarkMetrics {
	ctx := context.Background()

	collector := NewMetricsCollector()
	var totalProduce, totalLease, totalComplete int64

	for i := 0; i < iterations; i++ {
		items := GenerateProduceItems(batchSize, payloadSize, benchmarkSeed+i)

		workflowStart := time.Now()

		produceStart := time.Now()
		var produceResp pb.QueueProduceResponse
		err := wb.client.QueueProduce(ctx, &pb.QueueProduceRequest{
			QueueName:      "benchmark",
			RequestTimeout: "30s",
			Items:          items,
		}, &produceResp)
		if err != nil {
			continue
		}
		totalProduce += time.Since(produceStart).Nanoseconds()

		leaseStart := time.Now()
		var leaseResp pb.QueueLeaseResponse
		err = wb.client.QueueLease(ctx, &pb.QueueLeaseRequest{
			QueueName:      "benchmark",
			ClientId:       "bench-client",
			RequestTimeout: "30s",
			BatchSize:      int32(batchSize),
		}, &leaseResp)
		if err != nil {
			continue
		}
		totalLease += time.Since(leaseStart).Nanoseconds()

		ids := make([]string, len(leaseResp.Items))
		for j, item := range leaseResp.Items {
			ids[j] = item.Id
		}

		completeStart := time.Now()
		var completeResp pb.QueueCompleteResponse
		err = wb.client.QueueComplete(ctx, &pb.QueueCompleteRequest{
			QueueName:      leaseResp.QueueName,
			Partition:      leaseResp.Partition,
			RequestTimeout: "30s",
			Ids:            ids,
		}, &completeResp)
		if err != nil {
			continue
		}
		totalComplete += time.Since(completeStart).Nanoseconds()

		collector.RecordLatency(time.Since(workflowStart))
	}

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	return collector.Finalize(OpWorkflow, int(payloadSize), batchSize, 1, 0, iterations, iterations*batchSize, memStats)
}

func (wb *WorkflowBenchmark) RunConcurrentWorkflow(concurrency int, payloadSize PayloadSize, batchSize, iterations int) BenchmarkMetrics {
	ctx := context.Background()

	addr := wb.daemon.Listener.Addr().String()
	clients := make([]api.ClientInterface, concurrency)
	var err error
	for i := 0; i < concurrency; i++ {
		clients[i], err = api.NewClient(api.WithNoTLS(addr))
		if err != nil {
			return BenchmarkMetrics{}
		}
	}

	collectors := make([]*MetricsCollector, concurrency)
	for i := 0; i < concurrency; i++ {
		collectors[i] = NewMetricsCollector()
	}

	var wg sync.WaitGroup
	wg.Add(concurrency)

	for i := 0; i < concurrency; i++ {
		go func(clientIdx int) {
			defer wg.Done()
			client := clients[clientIdx]
			collector := collectors[clientIdx]

			for j := 0; j < iterations; j++ {
				items := GenerateProduceItems(batchSize, payloadSize, benchmarkSeed+clientIdx*1000+j)

				workflowStart := time.Now()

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

				var completeResp pb.QueueCompleteResponse
				err = client.QueueComplete(ctx, &pb.QueueCompleteRequest{
					QueueName:      leaseResp.QueueName,
					Partition:      leaseResp.Partition,
					RequestTimeout: "30s",
					Ids:            ids,
				}, &completeResp)
				if err != nil {
					continue
				}

				collector.RecordLatency(time.Since(workflowStart))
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

	return combined.Finalize(OpWorkflow, int(payloadSize), batchSize, concurrency, 0, concurrency*iterations, concurrency*iterations*batchSize, memStats)
}

func (wb *WorkflowBenchmark) Shutdown() error {
	ctx := context.Background()
	return wb.daemon.Shutdown(ctx)
}

func BenchmarkCompleteWorkflow(b *testing.B) {
	payloadSizes := []PayloadSize{Payload1KB, Payload10KB, Payload100KB}
	batchSizes := []int{1, 10, 100}

	for _, payloadSize := range payloadSizes {
		for _, batchSize := range batchSizes {
			const maxBytesPerRequest = 4 * 1024 * 1024
			maxItemsForPayload := maxBytesPerRequest / int(payloadSize)
			if batchSize > maxItemsForPayload {
				continue
			}

			name := fmt.Sprintf("Payload_%d_Batch_%d", payloadSize, batchSize)
			b.Run(name, func(b *testing.B) {
				wb, err := NewWorkflowBenchmark()
				if err != nil {
					b.Fatal(err)
				}
				defer func() { _ = wb.Shutdown() }()

				b.ReportAllocs()
				b.ResetTimer()

				for i := 0; i < b.N; i++ {
					items := GenerateProduceItems(batchSize, payloadSize, benchmarkSeed+i)

					ctx := context.Background()
					var produceResp pb.QueueProduceResponse
					err := wb.client.QueueProduce(ctx, &pb.QueueProduceRequest{
						QueueName:      "benchmark",
						RequestTimeout: "30s",
						Items:          items,
					}, &produceResp)
					if err != nil {
						b.Error(err)
						continue
					}

					var leaseResp pb.QueueLeaseResponse
					err = wb.client.QueueLease(ctx, &pb.QueueLeaseRequest{
						QueueName:      "benchmark",
						ClientId:       "bench-client",
						RequestTimeout: "30s",
						BatchSize:      int32(batchSize),
					}, &leaseResp)
					if err != nil {
						b.Error(err)
						continue
					}

					ids := make([]string, len(leaseResp.Items))
					for j, item := range leaseResp.Items {
						ids[j] = item.Id
					}

					var completeResp pb.QueueCompleteResponse
					err = wb.client.QueueComplete(ctx, &pb.QueueCompleteRequest{
						QueueName:      leaseResp.QueueName,
						Partition:      leaseResp.Partition,
						RequestTimeout: "30s",
						Ids:            ids,
					}, &completeResp)
					if err != nil {
						b.Error(err)
					}
				}
			})
		}
	}
}
