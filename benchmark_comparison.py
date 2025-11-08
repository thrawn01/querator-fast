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
    import os

    mo.md("# Querator vs Querator-Fast: Performance Comparison")
    return mo, pd, px, go, make_subplots, os


@app.cell
def __(pd, os):
    # Load both benchmark datasets
    fast_path = "benchmarks/benchmark_results/benchmark_results.csv"
    orig_path = "../querator/benchmarks/benchmark_results/benchmark_results.csv"

    # Check if files exist
    fast_exists = os.path.exists(fast_path)
    orig_exists = os.path.exists(orig_path)

    if fast_exists:
        fast_df = pd.read_csv(fast_path)
        fast_df["implementation"] = "querator-fast"
    else:
        fast_df = pd.DataFrame()

    if orig_exists:
        orig_df = pd.read_csv(orig_path)
        orig_df["implementation"] = "querator"
    else:
        orig_df = pd.DataFrame()

    # Combine datasets
    if not fast_df.empty and not orig_df.empty:
        df = pd.concat([fast_df, orig_df], ignore_index=True)
    elif not fast_df.empty:
        df = fast_df
    elif not orig_df.empty:
        df = orig_df
    else:
        df = pd.DataFrame()

    if not df.empty:
        # Convert nanoseconds to milliseconds
        df["p50_ms"] = df["p50_ns"] / 1_000_000
        df["p95_ms"] = df["p95_ns"] / 1_000_000
        df["p99_ms"] = df["p99_ns"] / 1_000_000
        df["max_ms"] = df["max_ns"] / 1_000_000

        # Convert bytes to MB
        df["bytes_per_op_mb"] = df["bytes_per_op"] / 1_000_000

        # Convert payload size to human readable
        df["payload_kb"] = df["payload_size"] / 1024

    status = {
        "fast_exists": fast_exists,
        "orig_exists": orig_exists,
        "total_benchmarks": len(df) if not df.empty else 0
    }

    df, status
    return df, fast_df, fast_exists, fast_path, orig_df, orig_exists, orig_path, status


@app.cell
def __(mo, status, fast_exists, orig_exists):
    if not fast_exists and not orig_exists:
        mo.md("""
        ### ⚠️ No Benchmark Data Found

        Please run benchmarks first:

        ```bash
        # In querator-fast
        cd /path/to/querator-fast
        make benchmark-data

        # In querator
        cd /path/to/querator
        make benchmark-data
        ```
        """)
    elif not fast_exists:
        mo.md("""
        ### ⚠️ querator-fast benchmark data not found

        Run: `cd /path/to/querator-fast && make benchmark-data`
        """)
    elif not orig_exists:
        mo.md("""
        ### ⚠️ querator benchmark data not found

        Run: `cd /path/to/querator && make benchmark-data`
        """)
    else:
        mo.md(f"""
        ### ✅ Loaded {status['total_benchmarks']} benchmarks from both implementations
        """)
    return


@app.cell
def __(mo, df):
    if df.empty:
        mo.stop(True, mo.md("No data to visualize"))

    mo.md("""
    ## Performance Overview Comparison

    Direct comparison of key metrics between implementations:
    """)
    return


@app.cell
def __(df, mo):
    # Summary statistics by implementation
    if "implementation" in df.columns:
        summary = df.groupby("implementation").agg({
            "ops_per_sec": ["max", "mean"],
            "p99_ms": ["max", "mean"],
            "bytes_per_op_mb": "mean"
        }).round(2)

        mo.md(f"""
        ### Performance Summary by Implementation

        {summary.to_markdown()}
        """)
    return summary,


@app.cell
def __(df, px):
    # Throughput comparison by operation and implementation
    fig_throughput_comp = px.bar(
        df,
        x="operation",
        y="ops_per_sec",
        color="implementation",
        barmode="group",
        facet_col="payload_kb",
        facet_col_wrap=3,
        title="Throughput Comparison: Operations/sec by Payload Size",
        labels={"ops_per_sec": "Operations/sec", "operation": "Operation"},
        height=600
    )
    fig_throughput_comp
    return fig_throughput_comp,


@app.cell
def __(df, px):
    # P99 latency comparison
    fig_latency_comp = px.bar(
        df,
        x="operation",
        y="p99_ms",
        color="implementation",
        barmode="group",
        facet_col="payload_kb",
        facet_col_wrap=3,
        title="P99 Latency Comparison by Payload Size",
        labels={"p99_ms": "P99 Latency (ms)", "operation": "Operation"},
        height=600
    )
    fig_latency_comp
    return fig_latency_comp,


@app.cell
def __(mo):
    mo.md("""
    ## Speedup Analysis

    How much faster is querator-fast compared to querator:
    """)
    return


@app.cell
def __(df, pd):
    # Calculate speedup (fast / original)
    if "implementation" in df.columns and len(df["implementation"].unique()) == 2:
        # Pivot to compare implementations
        speedup_df = df.pivot_table(
            values="ops_per_sec",
            index=["operation", "payload_kb", "batch_size"],
            columns="implementation",
            aggfunc="mean"
        ).reset_index()

        if "querator-fast" in speedup_df.columns and "querator" in speedup_df.columns:
            speedup_df["speedup"] = speedup_df["querator-fast"] / speedup_df["querator"]
            speedup_df["percent_improvement"] = (speedup_df["speedup"] - 1) * 100
        else:
            speedup_df = pd.DataFrame()
    else:
        speedup_df = pd.DataFrame()

    speedup_df
    return speedup_df,


@app.cell
def __(speedup_df, px):
    if not speedup_df.empty and "speedup" in speedup_df.columns:
        fig_speedup = px.bar(
            speedup_df,
            x="batch_size",
            y="speedup",
            color="operation",
            facet_col="payload_kb",
            facet_col_wrap=3,
            title="Speedup Factor (querator-fast / querator)",
            labels={"speedup": "Speedup (×)", "batch_size": "Batch Size"},
            height=600
        )
        fig_speedup.add_hline(y=1.0, line_dash="dash", line_color="red",
                             annotation_text="No difference")
        fig_speedup
    return fig_speedup,


@app.cell
def __(speedup_df, mo):
    if not speedup_df.empty and "speedup" in speedup_df.columns:
        avg_speedup = speedup_df["speedup"].mean()
        max_speedup = speedup_df["speedup"].max()
        min_speedup = speedup_df["speedup"].min()

        max_speedup_row = speedup_df.loc[speedup_df["speedup"].idxmax()]

        mo.md(f"""
        ### Speedup Statistics

        - **Average Speedup**: {avg_speedup:.2f}× ({(avg_speedup-1)*100:.1f}% improvement)
        - **Maximum Speedup**: {max_speedup:.2f}× for {max_speedup_row['operation']}
          (payload={max_speedup_row['payload_kb']:.1f}KB, batch={int(max_speedup_row['batch_size'])})
        - **Minimum Speedup**: {min_speedup:.2f}×
        """)
    return avg_speedup, max_speedup, max_speedup_row, min_speedup


@app.cell
def __(mo):
    mo.md("""
    ## Batch Size Scaling Comparison

    How performance scales with batch size for each implementation:
    """)
    return


@app.cell
def __(df, px):
    fig_batch_scaling = px.line(
        df,
        x="batch_size",
        y="ops_per_sec",
        color="implementation",
        line_dash="operation",
        facet_col="payload_kb",
        facet_col_wrap=3,
        title="Batch Size Scaling by Implementation",
        labels={"ops_per_sec": "Operations/sec", "batch_size": "Batch Size"},
        markers=True,
        log_x=True,
        height=600
    )
    fig_batch_scaling
    return fig_batch_scaling,


@app.cell
def __(mo):
    mo.md("""
    ## Latency Percentiles Comparison

    Comparing latency distributions between implementations:
    """)
    return


@app.cell
def __(df, make_subplots, go):
    # Create latency percentile comparison for each operation
    operations = df["operation"].unique()

    fig_latency_percentiles = make_subplots(
        rows=1, cols=len(operations),
        subplot_titles=[f"{op.capitalize()}" for op in operations]
    )

    colors = {"querator-fast": "blue", "querator": "orange"}
    percentiles = ["p50_ms", "p95_ms", "p99_ms"]
    percentile_names = {"p50_ms": "P50", "p95_ms": "P95", "p99_ms": "P99"}

    for idx, op in enumerate(operations, 1):
        op_data = df[df["operation"] == op]

        for impl in op_data["implementation"].unique():
            impl_data = op_data[op_data["implementation"] == impl].sort_values("payload_kb")

            for percentile in percentiles:
                fig_latency_percentiles.add_trace(
                    go.Scatter(
                        x=impl_data["payload_kb"],
                        y=impl_data[percentile],
                        mode="lines+markers",
                        name=f"{impl} - {percentile_names[percentile]}",
                        line=dict(color=colors.get(impl, "gray")),
                        showlegend=(idx == 1)
                    ),
                    row=1, col=idx
                )

    fig_latency_percentiles.update_xaxes(title_text="Payload Size (KB)")
    fig_latency_percentiles.update_yaxes(title_text="Latency (ms)", row=1, col=1)
    fig_latency_percentiles.update_layout(
        height=400,
        title_text="Latency Percentiles by Operation"
    )

    fig_latency_percentiles
    return (
        colors,
        fig_latency_percentiles,
        idx,
        impl,
        impl_data,
        op,
        op_data,
        operations,
        percentile,
        percentile_names,
        percentiles,
    )


@app.cell
def __(mo):
    mo.md("""
    ## Memory Efficiency Comparison

    Comparing memory usage between implementations:
    """)
    return


@app.cell
def __(df, px):
    fig_memory = px.scatter(
        df,
        x="ops_per_sec",
        y="bytes_per_op_mb",
        color="implementation",
        symbol="operation",
        size="payload_kb",
        hover_data=["operation", "payload_kb", "batch_size", "p99_ms"],
        title="Memory Efficiency vs Throughput",
        labels={"ops_per_sec": "Operations/sec", "bytes_per_op_mb": "Memory (MB/op)"},
        log_x=True,
        log_y=True,
        height=500
    )
    fig_memory
    return fig_memory,


@app.cell
def __(df, px):
    fig_allocs = px.scatter(
        df,
        x="ops_per_sec",
        y="allocs_per_op",
        color="implementation",
        symbol="operation",
        size="payload_kb",
        hover_data=["operation", "payload_kb", "batch_size"],
        title="Allocation Efficiency vs Throughput",
        labels={"ops_per_sec": "Operations/sec", "allocs_per_op": "Allocations/op"},
        log_x=True,
        height=500
    )
    fig_allocs
    return fig_allocs,


@app.cell
def __(mo):
    mo.md("""
    ## Operation-Specific Comparison

    Detailed comparison for each operation type:
    """)
    return


@app.cell
def __(df, make_subplots, go):
    # For each operation, create a detailed comparison
    ops_list = df["operation"].unique()

    for operation in ops_list:
        op_df = df[df["operation"] == operation]

        fig_op = make_subplots(
            rows=1, cols=3,
            subplot_titles=("Throughput", "P99 Latency", "Memory Usage")
        )

        for impl in op_df["implementation"].unique():
            impl_df = op_df[op_df["implementation"] == impl].sort_values("payload_kb")

            # Throughput
            fig_op.add_trace(
                go.Scatter(
                    x=impl_df["payload_kb"],
                    y=impl_df["ops_per_sec"],
                    mode="lines+markers",
                    name=impl
                ),
                row=1, col=1
            )

            # Latency
            fig_op.add_trace(
                go.Scatter(
                    x=impl_df["payload_kb"],
                    y=impl_df["p99_ms"],
                    mode="lines+markers",
                    name=impl,
                    showlegend=False
                ),
                row=1, col=2
            )

            # Memory
            fig_op.add_trace(
                go.Scatter(
                    x=impl_df["payload_kb"],
                    y=impl_df["bytes_per_op_mb"],
                    mode="lines+markers",
                    name=impl,
                    showlegend=False
                ),
                row=1, col=3
            )

        fig_op.update_xaxes(title_text="Payload (KB)")
        fig_op.update_yaxes(title_text="Ops/sec", row=1, col=1)
        fig_op.update_yaxes(title_text="P99 Latency (ms)", row=1, col=2)
        fig_op.update_yaxes(title_text="Memory (MB/op)", row=1, col=3)
        fig_op.update_layout(
            height=350,
            title_text=f"{operation.capitalize()} Operation Comparison"
        )

        fig_op
    return fig_op, impl_df, op_df, operation, ops_list


@app.cell
def __(mo):
    mo.md("""
    ## Raw Data Explorer

    View and filter the combined benchmark data:
    """)
    return


@app.cell
def __(df, mo):
    # Interactive data table
    mo.ui.table(
        df,
        selection="multi",
        page_size=20
    )
    return


if __name__ == "__main__":
    app.run()
