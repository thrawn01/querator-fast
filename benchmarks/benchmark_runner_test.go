package api_test

import (
	"context"
	"runtime"
	"time"

	api "github.com/kapetan-io/querator-fast"
	pb "github.com/kapetan-io/querator-fast/proto/v1"
)

type BenchmarkRunner struct {
	results []BenchmarkMetrics
}

func NewBenchmarkRunner() *BenchmarkRunner {
	return &BenchmarkRunner{
		results: make([]BenchmarkMetrics, 0),
	}
}

func (r *BenchmarkRunner) RunProduceBenchmarks() error {
	payloadSizes := []PayloadSize{Payload100B, Payload1KB, Payload10KB}
	batchSizes := []int{1, 10, 100}

	for _, payloadSize := range payloadSizes {
		for _, batchSize := range batchSizes {
			metrics, err := r.runProduceBenchmark(int(payloadSize), batchSize, 1, 0, 100)
			if err != nil {
				return err
			}
			r.results = append(r.results, metrics)
		}
	}

	return nil
}

func (r *BenchmarkRunner) runProduceBenchmark(payloadSize, batchSize, concurrency, queueDepth, iterations int) (BenchmarkMetrics, error) {
	ctx := context.Background()
	d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
	if err != nil {
		return BenchmarkMetrics{}, err
	}
	defer func() { _ = d.Shutdown(ctx) }()

	client := d.MustClient()
	items := GenerateProduceItems(batchSize, PayloadSize(payloadSize), benchmarkSeed)

	collector := NewMetricsCollector()

	for i := 0; i < iterations; i++ {
		start := time.Now()
		var resp pb.QueueProduceResponse
		err := client.QueueProduce(ctx, &pb.QueueProduceRequest{
			QueueName:      "benchmark",
			RequestTimeout: "30s",
			Items:          items,
		}, &resp)
		if err != nil {
			return BenchmarkMetrics{}, err
		}
		collector.RecordLatency(time.Since(start))
	}

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	return collector.Finalize(OpProduce, payloadSize, batchSize, concurrency, queueDepth, iterations, iterations*batchSize, memStats), nil
}

func (r *BenchmarkRunner) RunLeaseBenchmarks() error {
	payloadSizes := []PayloadSize{Payload100B, Payload1KB, Payload10KB}
	batchSizes := []int{1, 10, 100}

	for _, payloadSize := range payloadSizes {
		for _, batchSize := range batchSizes {
			metrics, err := r.runLeaseBenchmark(int(payloadSize), batchSize, 1, 500, 50)
			if err != nil {
				return err
			}
			r.results = append(r.results, metrics)
		}
	}

	return nil
}

func (r *BenchmarkRunner) runLeaseBenchmark(payloadSize, batchSize, concurrency, queueDepth, iterations int) (BenchmarkMetrics, error) {
	ctx := context.Background()
	d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
	if err != nil {
		return BenchmarkMetrics{}, err
	}
	defer func() { _ = d.Shutdown(ctx) }()

	client := d.MustClient()

	const maxBatchSize = 100
	batches := (queueDepth + maxBatchSize - 1) / maxBatchSize
	for i := 0; i < batches; i++ {
		remaining := queueDepth - (i * maxBatchSize)
		if remaining > maxBatchSize {
			remaining = maxBatchSize
		}

		items := GenerateProduceItems(remaining, PayloadSize(payloadSize), benchmarkSeed+i)
		var produceResp pb.QueueProduceResponse
		err = client.QueueProduce(ctx, &pb.QueueProduceRequest{
			QueueName:      "benchmark",
			RequestTimeout: "30s",
			Items:          items,
		}, &produceResp)
		if err != nil {
			return BenchmarkMetrics{}, err
		}
	}

	collector := NewMetricsCollector()

	for i := 0; i < iterations; i++ {
		start := time.Now()
		var resp pb.QueueLeaseResponse
		err := client.QueueLease(ctx, &pb.QueueLeaseRequest{
			QueueName:      "benchmark",
			ClientId:       "bench-client",
			RequestTimeout: "30s",
			BatchSize:      int32(batchSize),
		}, &resp)
		if err != nil {
			return BenchmarkMetrics{}, err
		}
		collector.RecordLatency(time.Since(start))
	}

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	return collector.Finalize(OpLease, payloadSize, batchSize, concurrency, queueDepth, iterations, iterations*batchSize, memStats), nil
}

func (r *BenchmarkRunner) RunCompleteBenchmarks() error {
	batchSizes := []int{1, 10, 100}

	for _, batchSize := range batchSizes {
		metrics, err := r.runCompleteBenchmark(1024, batchSize, 1, 0, 100)
		if err != nil {
			return err
		}
		r.results = append(r.results, metrics)
	}

	return nil
}

func (r *BenchmarkRunner) runCompleteBenchmark(payloadSize, batchSize, concurrency, queueDepth, iterations int) (BenchmarkMetrics, error) {
	ctx := context.Background()
	d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
	if err != nil {
		return BenchmarkMetrics{}, err
	}
	defer func() { _ = d.Shutdown(ctx) }()

	client := d.MustClient()

	collector := NewMetricsCollector()

	for i := 0; i < iterations; i++ {
		items := GenerateProduceItems(batchSize, PayloadSize(payloadSize), benchmarkSeed+i)

		var produceResp pb.QueueProduceResponse
		err := client.QueueProduce(ctx, &pb.QueueProduceRequest{
			QueueName:      "benchmark",
			RequestTimeout: "30s",
			Items:          items,
		}, &produceResp)
		if err != nil {
			return BenchmarkMetrics{}, err
		}

		var leaseResp pb.QueueLeaseResponse
		err = client.QueueLease(ctx, &pb.QueueLeaseRequest{
			QueueName:      "benchmark",
			ClientId:       "bench-client",
			RequestTimeout: "30s",
			BatchSize:      int32(batchSize),
		}, &leaseResp)
		if err != nil {
			return BenchmarkMetrics{}, err
		}

		ids := make([]string, len(leaseResp.Items))
		for j, item := range leaseResp.Items {
			ids[j] = item.Id
		}

		start := time.Now()
		var resp pb.QueueCompleteResponse
		err = client.QueueComplete(ctx, &pb.QueueCompleteRequest{
			QueueName:      leaseResp.QueueName,
			Partition:      leaseResp.Partition,
			RequestTimeout: "30s",
			Ids:            ids,
		}, &resp)
		if err != nil {
			return BenchmarkMetrics{}, err
		}
		collector.RecordLatency(time.Since(start))
	}

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	return collector.Finalize(OpComplete, payloadSize, batchSize, concurrency, queueDepth, iterations, iterations*batchSize, memStats), nil
}

func (r *BenchmarkRunner) SaveResults(outputDir string) error {
	if err := WriteBenchmarkResults(r.results, FormatText, outputDir+"/benchmark_results.txt"); err != nil {
		return err
	}

	if err := WriteBenchmarkResults(r.results, FormatJSON, outputDir+"/benchmark_results.json"); err != nil {
		return err
	}

	if err := WriteBenchmarkResults(r.results, FormatCSV, outputDir+"/benchmark_results.csv"); err != nil {
		return err
	}

	return nil
}
