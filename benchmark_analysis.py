import marimo

__generated_with = "0.17.7"
app = marimo.App(width="medium")


@app.cell
def __():
    import marimo as mo
    import pandas as pd
    import plotly.express as px
    import plotly.graph_objects as go
    from plotly.subplots import make_subplots

    mo.md("# Querator Benchmark Analysis")
    return mo, pd, px, go, make_subplots


@app.cell
def __(pd):
    # Load benchmark data
    df = pd.read_csv("benchmarks/benchmark_results/benchmark_results.csv")

    # Convert nanoseconds to milliseconds for better readability
    df["p50_ms"] = df["p50_ns"] / 1_000_000
    df["p95_ms"] = df["p95_ns"] / 1_000_000
    df["p99_ms"] = df["p99_ns"] / 1_000_000
    df["max_ms"] = df["max_ns"] / 1_000_000

    # Convert bytes to MB for better readability
    df["bytes_per_op_mb"] = df["bytes_per_op"] / 1_000_000

    # Convert payload size to human readable
    df["payload_kb"] = df["payload_size"] / 1024

    df
    return df,


@app.cell
def __(mo):
    mo.md("""
    ## Performance Overview Dashboard

    Key metrics across all benchmark operations:
    """)
    return


@app.cell
def __(df, mo):
    # Summary statistics
    max_throughput = df.loc[df["ops_per_sec"].idxmax()]
    slowest_p99 = df.loc[df["p99_ms"].idxmax()]
    best_memory = df.loc[df["bytes_per_op_mb"].idxmin()]

    mo.md(f"""
    ### Key Findings

    - **Maximum Throughput**: {max_throughput['ops_per_sec']:,.2f} ops/sec
      ({max_throughput['operation']}, payload={max_throughput['payload_kb']:.1f}KB, batch={int(max_throughput['batch_size'])})

    - **Slowest P99 Latency**: {slowest_p99['p99_ms']:.2f} ms
      ({slowest_p99['operation']}, payload={slowest_p99['payload_kb']:.1f}KB, batch={int(slowest_p99['batch_size'])})

    - **Best Memory Efficiency**: {best_memory['bytes_per_op_mb']:.2f} MB/op
      ({best_memory['operation']}, payload={best_memory['payload_kb']:.1f}KB, batch={int(best_memory['batch_size'])})

    - **Total Benchmarks**: {len(df)}
    """)
    return best_memory, max_throughput, slowest_p99


@app.cell
def __(df, go, make_subplots):
    # Create throughput overview by operation
    fig_overview = make_subplots(
        rows=2, cols=2,
        subplot_titles=("Throughput by Operation", "P99 Latency by Operation",
                       "Memory Usage by Operation", "Allocations per Operation"),
        specs=[[{"type": "bar"}, {"type": "bar"}],
               [{"type": "bar"}, {"type": "bar"}]]
    )

    # Group by operation for aggregated view
    ops_summary = df.groupby("operation").agg({
        "ops_per_sec": "mean",
        "p99_ms": "mean",
        "bytes_per_op_mb": "mean",
        "allocs_per_op": "mean"
    }).reset_index()

    # Throughput
    fig_overview.add_trace(
        go.Bar(x=ops_summary["operation"], y=ops_summary["ops_per_sec"],
               name="Ops/sec", marker_color="lightblue"),
        row=1, col=1
    )

    # P99 Latency
    fig_overview.add_trace(
        go.Bar(x=ops_summary["operation"], y=ops_summary["p99_ms"],
               name="P99 (ms)", marker_color="lightcoral"),
        row=1, col=2
    )

    # Memory
    fig_overview.add_trace(
        go.Bar(x=ops_summary["operation"], y=ops_summary["bytes_per_op_mb"],
               name="MB/op", marker_color="lightgreen"),
        row=2, col=1
    )

    # Allocations
    fig_overview.add_trace(
        go.Bar(x=ops_summary["operation"], y=ops_summary["allocs_per_op"],
               name="Allocs/op", marker_color="lightyellow"),
        row=2, col=2
    )

    fig_overview.update_layout(
        height=600,
        showlegend=False,
        title_text="Performance Overview by Operation Type"
    )

    fig_overview.update_xaxes(title_text="Operation", row=2, col=1)
    fig_overview.update_xaxes(title_text="Operation", row=2, col=2)
    fig_overview.update_yaxes(title_text="Ops/sec", row=1, col=1)
    fig_overview.update_yaxes(title_text="Latency (ms)", row=1, col=2)
    fig_overview.update_yaxes(title_text="Memory (MB)", row=2, col=1)
    fig_overview.update_yaxes(title_text="Allocations", row=2, col=2)

    fig_overview
    return fig_overview, ops_summary


@app.cell
def __(mo):
    mo.md("""
    ## Scaling Analysis

    How performance changes with different parameters:
    """)
    return


@app.cell
def __(df, px):
    # Throughput vs Payload Size
    fig_payload = px.line(
        df,
        x="payload_kb",
        y="ops_per_sec",
        color="operation",
        facet_col="batch_size",
        title="Throughput vs Payload Size (by batch size)",
        labels={"payload_kb": "Payload Size (KB)", "ops_per_sec": "Operations/sec"},
        markers=True
    )
    fig_payload.update_layout(height=400)
    fig_payload
    return fig_payload,


@app.cell
def __(df, px):
    # Throughput vs Batch Size by Operation
    fig_batch = px.line(
        df,
        x="batch_size",
        y="ops_per_sec",
        color="operation",
        facet_col="payload_kb",
        title="Throughput vs Batch Size (by payload size)",
        labels={"batch_size": "Batch Size", "ops_per_sec": "Operations/sec"},
        markers=True,
        log_x=True
    )
    fig_batch.update_layout(height=400)
    fig_batch
    return fig_batch,


@app.cell
def __(df, make_subplots, go):
    # Latency percentiles comparison
    fig_latency = make_subplots(
        rows=1, cols=3,
        subplot_titles=("Produce Latency", "Lease Latency", "Complete Latency")
    )

    operations = ["produce", "lease", "complete"]
    colors = {"p50_ms": "blue", "p95_ms": "orange", "p99_ms": "red"}

    for idx, op in enumerate(operations, 1):
        op_data = df[df["operation"] == op].sort_values("payload_kb")

        for percentile, color in colors.items():
            fig_latency.add_trace(
                go.Scatter(
                    x=op_data["payload_kb"],
                    y=op_data[percentile],
                    mode="lines+markers",
                    name=percentile.replace("_ms", ""),
                    marker_color=color,
                    showlegend=(idx == 1)
                ),
                row=1, col=idx
            )

    fig_latency.update_xaxes(title_text="Payload Size (KB)")
    fig_latency.update_yaxes(title_text="Latency (ms)", row=1, col=1)
    fig_latency.update_layout(
        height=400,
        title_text="Latency Percentiles by Operation and Payload Size"
    )

    fig_latency
    return colors, fig_latency, idx, op, op_data, operations, percentile


@app.cell
def __(df, px):
    # Items per second (throughput from items perspective)
    fig_items = px.bar(
        df,
        x="batch_size",
        y="items_per_sec",
        color="operation",
        facet_col="payload_kb",
        title="Item Throughput vs Batch Size",
        labels={"batch_size": "Batch Size", "items_per_sec": "Items/sec"},
        barmode="group"
    )
    fig_items.update_layout(height=400)
    fig_items
    return fig_items,


@app.cell
def __(mo):
    mo.md("""
    ## Operation Comparisons

    Direct comparison between different operations:
    """)
    return


@app.cell
def __(df, px):
    # Throughput comparison across operations for small payloads
    small_payload = df[df["payload_kb"] <= 1.0]

    fig_compare_throughput = px.bar(
        small_payload,
        x="batch_size",
        y="ops_per_sec",
        color="operation",
        title="Operation Throughput Comparison (Small Payloads ≤1KB)",
        labels={"batch_size": "Batch Size", "ops_per_sec": "Operations/sec"},
        barmode="group",
        log_x=True
    )
    fig_compare_throughput.update_layout(height=400)
    fig_compare_throughput
    return fig_compare_throughput, small_payload


@app.cell
def __(df, px):
    # Memory efficiency comparison
    fig_memory = px.scatter(
        df,
        x="ops_per_sec",
        y="bytes_per_op_mb",
        color="operation",
        size="batch_size",
        hover_data=["payload_kb", "batch_size", "p99_ms"],
        title="Memory Efficiency vs Throughput",
        labels={"ops_per_sec": "Operations/sec", "bytes_per_op_mb": "Memory (MB/op)"},
        log_x=True,
        log_y=True
    )
    fig_memory.update_layout(height=500)
    fig_memory
    return fig_memory,


@app.cell
def __(df, px):
    # Allocation efficiency
    fig_allocs = px.scatter(
        df,
        x="ops_per_sec",
        y="allocs_per_op",
        color="operation",
        size="payload_kb",
        hover_data=["payload_kb", "batch_size", "p99_ms"],
        title="Allocation Efficiency vs Throughput",
        labels={"ops_per_sec": "Operations/sec", "allocs_per_op": "Allocations/op"},
        log_x=True
    )
    fig_allocs.update_layout(height=500)
    fig_allocs
    return fig_allocs,


@app.cell
def __(df, go, make_subplots):
    # Performance vs batch size heatmap style
    fig_heatmap = make_subplots(
        rows=1, cols=3,
        subplot_titles=("Produce", "Lease", "Complete"),
        specs=[[{"type": "heatmap"}, {"type": "heatmap"}, {"type": "heatmap"}]]
    )

    operations_heat = ["produce", "lease", "complete"]

    for idx_heat, op_heat in enumerate(operations_heat, 1):
        op_data_heat = df[df["operation"] == op_heat]

        # Create pivot table for heatmap
        pivot = op_data_heat.pivot_table(
            values="ops_per_sec",
            index="payload_kb",
            columns="batch_size",
            aggfunc="mean"
        )

        fig_heatmap.add_trace(
            go.Heatmap(
                z=pivot.values,
                x=pivot.columns,
                y=pivot.index,
                colorscale="Viridis",
                showscale=(idx_heat == 3)
            ),
            row=1, col=idx_heat
        )

    fig_heatmap.update_xaxes(title_text="Batch Size")
    fig_heatmap.update_yaxes(title_text="Payload (KB)", row=1, col=1)
    fig_heatmap.update_layout(
        height=400,
        title_text="Throughput Heatmap: Payload Size vs Batch Size"
    )

    fig_heatmap
    return fig_heatmap, idx_heat, op_data_heat, op_heat, operations_heat, pivot


@app.cell
def __(mo):
    mo.md("""
    ## Raw Data Explorer

    View and filter the raw benchmark data:
    """)
    return


@app.cell
def __(df, mo):
    # Interactive data table
    mo.ui.table(
        df,
        selection="multi",
        page_size=10
    )
    return


if __name__ == "__main__":
    app.run()
