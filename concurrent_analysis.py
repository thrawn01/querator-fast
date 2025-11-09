import marimo

__generated_with = "0.17.7"
app = marimo.App(width="medium")


@app.cell
def _():
    import marimo as mo
    import pandas as pd
    import plotly.express as px
    import plotly.graph_objects as go
    from pathlib import Path
    return Path, go, mo, pd, px


@app.cell
def _(mo):
    mo.md("""
    # Concurrent Throughput Benchmark Analysis

    This notebook analyzes the concurrent client throughput benchmarks for querator-fast.

    **Key Questions:**
    - How does throughput scale with concurrent clients?
    - What's the optimal batch size for concurrent workloads?
    - Where's the saturation point (diminishing returns)?
    - How do partition counts affect performance?
    """)
    return


@app.cell
def _(Path, pd):
    # Load the concurrent benchmark results
    csv_path = Path("benchmarks/benchmark_results/concurrent_throughput_results.csv")

    if not csv_path.exists():
        df = pd.DataFrame()
        error_msg = f"❌ Benchmark results not found at {csv_path}\n\nRun: make benchmark-concurrent-quick"
    else:
        df = pd.read_csv(csv_path)
        error_msg = None

    df.head() if not df.empty else error_msg
    return (df,)


@app.cell
def _(df, mo):
    if df.empty:
        mo.stop(True, mo.md("Please run benchmarks first: `make benchmark-concurrent-quick`"))

    mo.md(f"## Dataset Overview\n\nLoaded **{len(df)}** benchmark configurations")
    return


@app.cell
def _(df):
    # Summary statistics
    summary = df.groupby(['concurrency']).agg({
        'items_per_sec': ['mean', 'std', 'min', 'max'],
        'p99_cycle_ms': ['mean', 'min', 'max']
    }).round(2)
    summary
    return


@app.cell
def _(mo):
    mo.md("""
    ## Throughput Scaling by Concurrency
    """)
    return


@app.cell
def _(df, px):
    # Throughput scaling across all configurations
    fig_scaling = px.line(
        df.sort_values('concurrency'),
        x='concurrency',
        y='items_per_sec',
        color='batch_size',
        facet_col='payload_size_bytes',
        line_dash='partitions',
        markers=True,
        labels={
            'concurrency': 'Concurrent Clients',
            'items_per_sec': 'Items/sec',
            'batch_size': 'Batch Size',
            'payload_size_bytes': 'Payload Size (bytes)',
            'partitions': 'Partitions'
        },
        title='Throughput Scaling with Concurrent Clients',
        height=500
    )
    fig_scaling.update_layout(
        hovermode='x unified',
        legend=dict(orientation="v", yanchor="top", y=1, xanchor="left", x=1.02)
    )
    fig_scaling
    return


@app.cell
def _(mo):
    mo.md("""
    ## Speedup Analysis (vs Single Client)
    """)
    return


@app.cell
def _(df, go, pd):
    # Calculate speedup relative to single client for each configuration
    speedup_data = []

    for (payload, batch, partitions), group in df.groupby(['payload_size_bytes', 'batch_size', 'partitions']):
        baseline = group[group['concurrency'] == 1]['items_per_sec'].values
        if len(baseline) == 0:
            continue
        baseline_throughput = baseline[0]

        for _, row in group.iterrows():
            speedup = row['items_per_sec'] / baseline_throughput
            speedup_data.append({
                'concurrency': row['concurrency'],
                'speedup': speedup,
                'payload_size_bytes': payload,
                'batch_size': batch,
                'partitions': partitions,
                'config': f"{payload}B / batch={batch} / part={partitions}"
            })

    speedup_df = pd.DataFrame(speedup_data)

    # Plot speedup
    fig_speedup = go.Figure()

    for config in speedup_df['config'].unique():
        config_data = speedup_df[speedup_df['config'] == config].sort_values('concurrency')
        fig_speedup.add_trace(go.Scatter(
            x=config_data['concurrency'],
            y=config_data['speedup'],
            mode='lines+markers',
            name=config,
            hovertemplate='Clients: %{x}<br>Speedup: %{y:.2f}x'
        ))

    # Add linear scaling reference line
    max_concurrency = speedup_df['concurrency'].max()
    fig_speedup.add_trace(go.Scatter(
        x=[1, max_concurrency],
        y=[1, max_concurrency],
        mode='lines',
        name='Linear Scaling (ideal)',
        line=dict(dash='dash', color='gray'),
        hovertemplate='Ideal: %{y:.0f}x'
    ))

    fig_speedup.update_layout(
        title='Speedup vs Single Client',
        xaxis_title='Concurrent Clients',
        yaxis_title='Speedup (×)',
        hovermode='x unified',
        height=600,
        legend=dict(orientation="v", yanchor="top", y=1, xanchor="right", x=1.3)
    )

    fig_speedup
    return


@app.cell
def _(mo):
    mo.md("""
    ## Latency Impact of Concurrency
    """)
    return


@app.cell
def _(df, px):
    # P99 latency trends
    fig_latency = px.line(
        df.sort_values('concurrency'),
        x='concurrency',
        y='p99_cycle_ms',
        color='batch_size',
        facet_col='payload_size_bytes',
        line_dash='partitions',
        markers=True,
        labels={
            'concurrency': 'Concurrent Clients',
            'p99_cycle_ms': 'P99 Latency (ms)',
            'batch_size': 'Batch Size',
            'payload_size_bytes': 'Payload Size (bytes)',
            'partitions': 'Partitions'
        },
        title='P99 Latency vs Concurrency',
        height=500
    )
    fig_latency.update_layout(hovermode='x unified')
    fig_latency
    return


@app.cell
def _(mo):
    mo.md("""
    ## Batch Size Comparison
    """)
    return


@app.cell
def _(df, px):
    # Focus on 1KB payload, varying batch sizes
    df_1kb = df[df['payload_size_bytes'] == 1024].copy()

    fig_batch = px.bar(
        df_1kb,
        x='concurrency',
        y='items_per_sec',
        color='batch_size',
        barmode='group',
        facet_col='partitions',
        labels={
            'concurrency': 'Concurrent Clients',
            'items_per_sec': 'Items/sec',
            'batch_size': 'Batch Size',
            'partitions': 'Partitions'
        },
        title='Throughput by Batch Size (1KB payload)',
        height=500
    )
    fig_batch
    return


@app.cell
def _(mo):
    mo.md("""
    ## Efficiency Analysis
    """)
    return


@app.cell
def _(df, px):
    # Calculate efficiency: items/sec per client
    df_efficiency = df.copy()
    df_efficiency['items_per_sec_per_client'] = df_efficiency['items_per_sec'] / df_efficiency['concurrency']

    fig_efficiency = px.line(
        df_efficiency.sort_values('concurrency'),
        x='concurrency',
        y='items_per_sec_per_client',
        color='batch_size',
        facet_col='payload_size_bytes',
        line_dash='partitions',
        markers=True,
        labels={
            'concurrency': 'Concurrent Clients',
            'items_per_sec_per_client': 'Items/sec per Client',
            'batch_size': 'Batch Size',
            'payload_size_bytes': 'Payload Size (bytes)',
            'partitions': 'Partitions'
        },
        title='Per-Client Efficiency (items/sec per client)',
        height=500
    )
    fig_efficiency.update_layout(hovermode='x unified')
    fig_efficiency
    return


@app.cell
def _(mo):
    mo.md("""
    ## Key Metrics Table
    """)
    return


@app.cell
def _(df):
    # Show best configurations
    best_configs = df.nlargest(10, 'items_per_sec')[
        ['concurrency', 'partitions', 'payload_size_bytes', 'batch_size',
         'items_per_sec', 'cycles_per_sec', 'p99_cycle_ms']
    ].round(2)

    best_configs
    return


@app.cell
def _(mo):
    mo.md("""
    ## Saturation Point Detection

    Find where adding more clients gives < 10% throughput improvement
    """)
    return


@app.cell
def _(df, mo, pd):
    saturation_results = []

    for (payload, batch, partitions), group in df.groupby(['payload_size_bytes', 'batch_size', 'partitions']):
        sorted_group = group.sort_values('concurrency')
        prev_throughput = None
        saturation_point = None

        for _, row in sorted_group.iterrows():
            if prev_throughput is not None:
                improvement = (row['items_per_sec'] - prev_throughput) / prev_throughput * 100
                if improvement < 10 and saturation_point is None:
                    saturation_point = row['concurrency']

            prev_throughput = row['items_per_sec']

        saturation_results.append({
            'payload_size_bytes': payload,
            'batch_size': batch,
            'partitions': partitions,
            'saturation_point': saturation_point if saturation_point else '>max tested',
            'max_throughput': sorted_group['items_per_sec'].max()
        })

    saturation_df = pd.DataFrame(saturation_results).sort_values('max_throughput', ascending=False)

    mo.ui.table(saturation_df)
    return


@app.cell
def _(mo):
    mo.md("""
    ## Export Summary

    Download this data for reports or further analysis
    """)
    return


@app.cell
def _(df, mo):
    summary_text = f"""
    # Concurrent Benchmark Summary

    Total Configurations: {len(df)}
    Concurrency Levels: {sorted(df['concurrency'].unique())}
    Partition Counts: {sorted(df['partitions'].unique())}
    Payload Sizes: {sorted(df['payload_size_bytes'].unique())}
    Batch Sizes: {sorted(df['batch_size'].unique())}

    Peak Throughput: {df['items_per_sec'].max():.2f} items/sec
    Best Config: {df.loc[df['items_per_sec'].idxmax()][['concurrency', 'partitions', 'payload_size_bytes', 'batch_size']].to_dict()}
    """

    mo.md(summary_text)
    return


if __name__ == "__main__":
    app.run()
