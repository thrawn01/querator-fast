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

func RunStressBenchmark(concurrency, queueDepth int, payloadSize PayloadSize, batchSize int) []BenchmarkMetrics {
	ctx := context.Background()

	d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
	if err != nil {
		return nil
	}
	defer func() { _ = d.Shutdown(ctx) }()

	addr := d.Listener.Addr().String()
	clients := make([]api.ClientInterface, concurrency)
	for i := 0; i < concurrency; i++ {
		clients[i], err = api.NewClient(api.WithNoTLS(addr))
		if err != nil {
			return nil
		}
	}

	if queueDepth > 0 {
		client := d.MustClient()
		const prepopBatchSize = 1000
		batches := (queueDepth + prepopBatchSize - 1) / prepopBatchSize

		for i := 0; i < batches; i++ {
			remaining := queueDepth - (i * prepopBatchSize)
			if remaining > prepopBatchSize {
				remaining = prepopBatchSize
			}

			items := GenerateProduceItems(remaining, payloadSize, benchmarkSeed+i)
			var resp pb.QueueProduceResponse
			err := client.QueueProduce(ctx, &pb.QueueProduceRequest{
				QueueName:      "benchmark",
				RequestTimeout: "30s",
				Items:          items,
			}, &resp)
			if err != nil {
				return nil
			}
		}
	}

	var results []BenchmarkMetrics

	produceCollectors := make([]*MetricsCollector, concurrency)
	for i := 0; i < concurrency; i++ {
		produceCollectors[i] = NewMetricsCollector()
	}

	var wg sync.WaitGroup
	wg.Add(concurrency)

	const iterations = 50
	for i := 0; i < concurrency; i++ {
		go func(clientIdx int) {
			defer wg.Done()
			client := clients[clientIdx]
			collector := produceCollectors[clientIdx]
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

	allProduceLatencies := []int64{}
	for _, c := range produceCollectors {
		allProduceLatencies = append(allProduceLatencies, c.latencies...)
	}

	combinedProduce := &MetricsCollector{
		latencies: allProduceLatencies,
		startTime: produceCollectors[0].startTime,
	}

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	results = append(results, combinedProduce.Finalize(OpProduce, int(payloadSize), batchSize, concurrency, queueDepth, concurrency*iterations, concurrency*iterations*batchSize, memStats))

	return results
}

func BenchmarkStressTest(b *testing.B) {
	stressConfigs := []struct {
		concurrency int
		queueDepth  int
		payloadSize PayloadSize
		batchSize   int
	}{
		{1, 0, Payload1KB, 10},
		{2, 0, Payload1KB, 10},
		{4, 0, Payload1KB, 10},
		{runtime.NumCPU(), 0, Payload1KB, 10},
		{2, 1000, Payload1KB, 10},
		{4, 1000, Payload1KB, 10},
	}

	for _, config := range stressConfigs {
		name := fmt.Sprintf("C%d_D%d_P%d_B%d", config.concurrency, config.queueDepth, config.payloadSize, config.batchSize)
		b.Run(name, func(b *testing.B) {
			ctx := context.Background()
			d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
			if err != nil {
				b.Fatal(err)
			}
			defer func() { _ = d.Shutdown(ctx) }()

			addr := d.Listener.Addr().String()
			clients := make([]api.ClientInterface, config.concurrency)
			for j := 0; j < config.concurrency; j++ {
				clients[j], err = api.NewClient(api.WithNoTLS(addr))
				if err != nil {
					b.Fatal(err)
				}
			}

			if config.queueDepth > 0 {
				client := d.MustClient()
				const prepopBatchSize = 100
				batches := (config.queueDepth + prepopBatchSize - 1) / prepopBatchSize

				for i := 0; i < batches; i++ {
					remaining := config.queueDepth - (i * prepopBatchSize)
					if remaining > prepopBatchSize {
						remaining = prepopBatchSize
					}

					items := GenerateProduceItems(remaining, config.payloadSize, benchmarkSeed+i)
					var resp pb.QueueProduceResponse
					_ = client.QueueProduce(ctx, &pb.QueueProduceRequest{
						QueueName:      "benchmark",
						RequestTimeout: "30s",
						Items:          items,
					}, &resp)
				}
			}

			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				var wg sync.WaitGroup
				wg.Add(config.concurrency)

				for j := 0; j < config.concurrency; j++ {
					go func(clientIdx int) {
						defer wg.Done()
						client := clients[clientIdx]
						items := GenerateProduceItems(config.batchSize, config.payloadSize, benchmarkSeed+clientIdx+i*config.concurrency)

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
