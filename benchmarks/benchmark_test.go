package api_test

import (
	"context"
	"fmt"
	"testing"

	api "github.com/kapetan-io/querator-fast"
	pb "github.com/kapetan-io/querator-fast/proto/v1"
)

func BenchmarkQueueProduce(b *testing.B) {
	ctx := context.Background()
	d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
	if err != nil {
		b.Fatal(err)
	}
	defer func() { _ = d.Shutdown(ctx) }()

	client := d.MustClient()

	items := GenerateProduceItems(1, Payload1KB, benchmarkSeed)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		var resp pb.QueueProduceResponse
		err := client.QueueProduce(ctx, &pb.QueueProduceRequest{
			QueueName:      "benchmark",
			RequestTimeout: "30s",
			Items:          items,
		}, &resp)
		if err != nil {
			b.Error(err)
		}
	}
}

func BenchmarkQueueLease(b *testing.B) {
	ctx := context.Background()
	d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
	if err != nil {
		b.Fatal(err)
	}
	defer func() { _ = d.Shutdown(ctx) }()

	client := d.MustClient()

	items := GenerateProduceItems(1000, Payload1KB, benchmarkSeed)
	var produceResp pb.QueueProduceResponse
	err = client.QueueProduce(ctx, &pb.QueueProduceRequest{
		QueueName:      "benchmark",
		RequestTimeout: "30s",
		Items:          items,
	}, &produceResp)
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		var resp pb.QueueLeaseResponse
		err := client.QueueLease(ctx, &pb.QueueLeaseRequest{
			QueueName:      "benchmark",
			ClientId:       "bench-client",
			RequestTimeout: "30s",
			BatchSize:      10,
		}, &resp)
		if err != nil {
			b.Error(err)
		}
	}
}

func BenchmarkProduceVaryingPayloadSize(b *testing.B) {
	payloadSizes := []PayloadSize{Payload100B, Payload1KB, Payload10KB, Payload100KB}

	for _, size := range payloadSizes {
		b.Run(fmt.Sprintf("Payload_%d", size), func(b *testing.B) {
			ctx := context.Background()
			d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
			if err != nil {
				b.Fatal(err)
			}
			defer func() { _ = d.Shutdown(ctx) }()

			client := d.MustClient()
			items := GenerateProduceItems(10, size, benchmarkSeed)

			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				var resp pb.QueueProduceResponse
				err := client.QueueProduce(ctx, &pb.QueueProduceRequest{
					QueueName:      "benchmark",
					RequestTimeout: "30s",
					Items:          items,
				}, &resp)
				if err != nil {
					b.Error(err)
				}
			}
		})
	}
}

func BenchmarkProduceVaryingBatchSize(b *testing.B) {
	batchSizes := GenerateBatchSizes()

	for _, batchSize := range batchSizes {
		b.Run(fmt.Sprintf("Batch_%d", batchSize), func(b *testing.B) {
			ctx := context.Background()
			d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
			if err != nil {
				b.Fatal(err)
			}
			defer func() { _ = d.Shutdown(ctx) }()

			client := d.MustClient()
			items := GenerateProduceItems(batchSize, Payload1KB, benchmarkSeed)

			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				var resp pb.QueueProduceResponse
				err := client.QueueProduce(ctx, &pb.QueueProduceRequest{
					QueueName:      "benchmark",
					RequestTimeout: "30s",
					Items:          items,
				}, &resp)
				if err != nil {
					b.Error(err)
				}
			}
		})
	}
}

func BenchmarkProduceCombinations(b *testing.B) {
	payloadSizes := []PayloadSize{Payload1KB, Payload10KB}
	batchSizes := []int{1, 10, 100}

	for _, payloadSize := range payloadSizes {
		for _, batchSize := range batchSizes {
			name := fmt.Sprintf("Payload_%d_Batch_%d", payloadSize, batchSize)
			b.Run(name, func(b *testing.B) {
				ctx := context.Background()
				d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
				if err != nil {
					b.Fatal(err)
				}
				defer func() { _ = d.Shutdown(ctx) }()

				client := d.MustClient()
				items := GenerateProduceItems(batchSize, payloadSize, benchmarkSeed)

				b.ReportAllocs()
				b.ResetTimer()

				for i := 0; i < b.N; i++ {
					var resp pb.QueueProduceResponse
					err := client.QueueProduce(ctx, &pb.QueueProduceRequest{
						QueueName:      "benchmark",
						RequestTimeout: "30s",
						Items:          items,
					}, &resp)
					if err != nil {
						b.Error(err)
					}
				}
			})
		}
	}
}

func BenchmarkLeaseVaryingPayloadSize(b *testing.B) {
	payloadSizes := []PayloadSize{Payload100B, Payload1KB, Payload10KB, Payload100KB}

	for _, size := range payloadSizes {
		b.Run(fmt.Sprintf("Payload_%d", size), func(b *testing.B) {
			ctx := context.Background()
			d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
			if err != nil {
				b.Fatal(err)
			}
			defer func() { _ = d.Shutdown(ctx) }()

			client := d.MustClient()

			const maxBytesPerBatch = 4 * 1024 * 1024
			itemsPerBatch := maxBytesPerBatch / int(size)
			if itemsPerBatch < 1 {
				itemsPerBatch = 1
			}
			if itemsPerBatch > 1000 {
				itemsPerBatch = 1000
			}

			const totalItems = 1000
			batches := (totalItems + itemsPerBatch - 1) / itemsPerBatch

			for i := 0; i < batches; i++ {
				remaining := totalItems - (i * itemsPerBatch)
				if remaining > itemsPerBatch {
					remaining = itemsPerBatch
				}

				items := GenerateProduceItems(remaining, size, benchmarkSeed+i)
				var produceResp pb.QueueProduceResponse
				err = client.QueueProduce(ctx, &pb.QueueProduceRequest{
					QueueName:      "benchmark",
					RequestTimeout: "30s",
					Items:          items,
				}, &produceResp)
				if err != nil {
					b.Fatal(err)
				}
			}

			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				var resp pb.QueueLeaseResponse
				err := client.QueueLease(ctx, &pb.QueueLeaseRequest{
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

func BenchmarkLeaseVaryingBatchSize(b *testing.B) {
	batchSizes := GenerateBatchSizes()

	for _, batchSize := range batchSizes {
		b.Run(fmt.Sprintf("Batch_%d", batchSize), func(b *testing.B) {
			ctx := context.Background()
			d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
			if err != nil {
				b.Fatal(err)
			}
			defer func() { _ = d.Shutdown(ctx) }()

			client := d.MustClient()

			const totalItems = 5000
			const itemsPerBatch = 1000

			batches := (totalItems + itemsPerBatch - 1) / itemsPerBatch
			for i := 0; i < batches; i++ {
				remaining := totalItems - (i * itemsPerBatch)
				if remaining > itemsPerBatch {
					remaining = itemsPerBatch
				}

				items := GenerateProduceItems(remaining, Payload1KB, benchmarkSeed+i)
				var produceResp pb.QueueProduceResponse
				err = client.QueueProduce(ctx, &pb.QueueProduceRequest{
					QueueName:      "benchmark",
					RequestTimeout: "30s",
					Items:          items,
				}, &produceResp)
				if err != nil {
					b.Fatal(err)
				}
			}

			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				var resp pb.QueueLeaseResponse
				err := client.QueueLease(ctx, &pb.QueueLeaseRequest{
					QueueName:      "benchmark",
					ClientId:       "bench-client",
					RequestTimeout: "30s",
					BatchSize:      int32(batchSize),
				}, &resp)
				if err != nil {
					b.Error(err)
				}
			}
		})
	}
}

func BenchmarkCompleteVaryingBatchSize(b *testing.B) {
	batchSizes := GenerateBatchSizes()

	for _, batchSize := range batchSizes {
		b.Run(fmt.Sprintf("Batch_%d", batchSize), func(b *testing.B) {
			ctx := context.Background()
			d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
			if err != nil {
				b.Fatal(err)
			}
			defer func() { _ = d.Shutdown(ctx) }()

			client := d.MustClient()
			items := GenerateProduceItems(batchSize, Payload1KB, benchmarkSeed)

			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				b.StopTimer()
				var produceResp pb.QueueProduceResponse
				err := client.QueueProduce(ctx, &pb.QueueProduceRequest{
					QueueName:      "benchmark",
					RequestTimeout: "30s",
					Items:          items,
				}, &produceResp)
				if err != nil {
					b.Error(err)
					continue
				}

				var leaseResp pb.QueueLeaseResponse
				err = client.QueueLease(ctx, &pb.QueueLeaseRequest{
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
				b.StartTimer()

				var resp pb.QueueCompleteResponse
				err = client.QueueComplete(ctx, &pb.QueueCompleteRequest{
					QueueName:      leaseResp.QueueName,
					Partition:      leaseResp.Partition,
					RequestTimeout: "30s",
					Ids:            ids,
				}, &resp)
				if err != nil {
					b.Error(err)
				}
			}
		})
	}
}

func BenchmarkQueueComplete(b *testing.B) {
	ctx := context.Background()
	d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
	if err != nil {
		b.Fatal(err)
	}
	defer func() { _ = d.Shutdown(ctx) }()

	client := d.MustClient()

	items := GenerateProduceItems(10, Payload1KB, benchmarkSeed)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		b.StopTimer()
		var produceResp pb.QueueProduceResponse
		err := client.QueueProduce(ctx, &pb.QueueProduceRequest{
			QueueName:      "benchmark",
			RequestTimeout: "30s",
			Items:          items,
		}, &produceResp)
		if err != nil {
			b.Error(err)
			continue
		}

		var leaseResp pb.QueueLeaseResponse
		err = client.QueueLease(ctx, &pb.QueueLeaseRequest{
			QueueName:      "benchmark",
			ClientId:       "bench-client",
			RequestTimeout: "30s",
			BatchSize:      10,
		}, &leaseResp)
		if err != nil {
			b.Error(err)
			continue
		}

		ids := make([]string, len(leaseResp.Items))
		for j, item := range leaseResp.Items {
			ids[j] = item.Id
		}
		b.StartTimer()

		var resp pb.QueueCompleteResponse
		err = client.QueueComplete(ctx, &pb.QueueCompleteRequest{
			QueueName:      leaseResp.QueueName,
			Partition:      leaseResp.Partition,
			RequestTimeout: "30s",
			Ids:            ids,
		}, &resp)
		if err != nil {
			b.Error(err)
		}
	}
}
