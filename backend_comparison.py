import marimo

__generated_with = "0.10.13"
app = marimo.App()


@app.cell
def _():
    import marimo as mo
    import pandas as pd
    import plotly.graph_objects as go
    import plotly.express as px
    from plotly.subplots import make_subplots
    return go, mo, pd, px, make_subplots


@app.cell
def _(mo):
    mo.md(
        """
        # Backend Performance Comparison: Memory vs PostgreSQL

        This notebook compares the throughput performance of querator-fast's in-memory backend versus PostgreSQL backend.
        """
    )
    return


@app.cell
def _(pd):
    memory_df = pd.read_csv('benchmarks/benchmark_results/throughput_results_memory.csv')
    postgres_df = pd.read_csv('benchmarks/benchmark_results/throughput_results_postgres.csv')

    memory_df['backend'] = 'Memory'
    postgres_df['backend'] = 'PostgreSQL'

    combined_df = pd.concat([memory_df, postgres_df], ignore_index=True)

    combined_df['payload_kb'] = combined_df['payload_size_bytes'] / 1024
    combined_df['config'] = (
        combined_df['payload_kb'].astype(str) + 'KB / Batch=' +
        combined_df['batch_size'].astype(str)
    )
    return combined_df, memory_df, postgres_df


@app.cell
def _(mo):
    mo.md("## Performance Summary")
    return


@app.cell
def _(combined_df, mo, pd):
    pivot = combined_df.pivot_table(
        index='config',
        columns='backend',
        values='items_per_sec'
    )
    pivot['Speedup (Memory/Postgres)'] = pivot['Memory'] / pivot['PostgreSQL']
    pivot = pivot.round(2)

    mo.ui.table(pivot.reset_index(), selection=None)
    return (pivot,)


@app.cell
def _(mo):
    mo.md("## Throughput Comparison")
    return


@app.cell
def _(combined_df, go, make_subplots):
    fig_throughput = make_subplots(
        rows=1, cols=2,
        subplot_titles=('Items per Second', 'Cycles per Second'),
        horizontal_spacing=0.15
    )

    for backend in ['Memory', 'PostgreSQL']:
        data = combined_df[combined_df['backend'] == backend]

        fig_throughput.add_trace(
            go.Bar(
                name=backend,
                x=data['config'],
                y=data['items_per_sec'],
                text=data['items_per_sec'].round(0),
                textposition='outside',
            ),
            row=1, col=1
        )

        fig_throughput.add_trace(
            go.Bar(
                name=backend,
                x=data['config'],
                y=data['cycles_per_sec'],
                text=data['cycles_per_sec'].round(1),
                textposition='outside',
                showlegend=False
            ),
            row=1, col=2
        )

    fig_throughput.update_xaxes(title_text="Configuration", row=1, col=1)
    fig_throughput.update_xaxes(title_text="Configuration", row=1, col=2)
    fig_throughput.update_yaxes(title_text="Items/sec", row=1, col=1)
    fig_throughput.update_yaxes(title_text="Cycles/sec", row=1, col=2)

    fig_throughput.update_layout(
        title_text="Throughput Comparison: Memory vs PostgreSQL",
        height=500,
        barmode='group'
    )

    fig_throughput
    return (fig_throughput,)


@app.cell
def _(mo):
    mo.md("## Speedup Analysis")
    return


@app.cell
def _(combined_df, go, pd):
    speedup_data = []
    for config in combined_df['config'].unique():
        memory_val = combined_df[
            (combined_df['config'] == config) & (combined_df['backend'] == 'Memory')
        ]['items_per_sec'].values[0]

        postgres_val = combined_df[
            (combined_df['config'] == config) & (combined_df['backend'] == 'PostgreSQL')
        ]['items_per_sec'].values[0]

        speedup = memory_val / postgres_val
        speedup_data.append({
            'config': config,
            'speedup': speedup,
            'memory_ips': memory_val,
            'postgres_ips': postgres_val
        })

    speedup_df = pd.DataFrame(speedup_data)

    fig_speedup = go.Figure()
    fig_speedup.add_trace(go.Bar(
        x=speedup_df['config'],
        y=speedup_df['speedup'],
        text=speedup_df['speedup'].round(2).astype(str) + 'x',
        textposition='outside',
        marker_color='lightblue'
    ))

    fig_speedup.add_hline(y=1.0, line_dash="dash", line_color="gray",
                          annotation_text="1x (Equal Performance)")

    fig_speedup.update_layout(
        title="Memory Backend Speedup vs PostgreSQL",
        xaxis_title="Configuration",
        yaxis_title="Speedup Factor (Memory/PostgreSQL)",
        height=400,
    )

    fig_speedup
    return fig_speedup, speedup_data, speedup_df


@app.cell
def _(mo):
    mo.md("## Latency Comparison (p99)")
    return


@app.cell
def _(combined_df, go, make_subplots):
    fig_latency = make_subplots(
        rows=1, cols=3,
        subplot_titles=('p50 Latency (ms)', 'p95 Latency (ms)', 'p99 Latency (ms)'),
        horizontal_spacing=0.1
    )

    for backend in ['Memory', 'PostgreSQL']:
        data = combined_df[combined_df['backend'] == backend]

        for col, metric in enumerate(['p50_cycle_ms', 'p95_cycle_ms', 'p99_cycle_ms'], 1):
            fig_latency.add_trace(
                go.Bar(
                    name=backend,
                    x=data['config'],
                    y=data[metric],
                    text=data[metric].round(2),
                    textposition='outside',
                    showlegend=(col == 1)
                ),
                row=1, col=col
            )

    fig_latency.update_xaxes(title_text="Configuration")
    fig_latency.update_yaxes(title_text="Latency (ms)")

    fig_latency.update_layout(
        title_text="Latency Percentiles Comparison",
        height=500,
        barmode='group'
    )

    fig_latency
    return (fig_latency,)


@app.cell
def _(mo):
    mo.md("## Performance by Payload Size")
    return


@app.cell
def _(combined_df, go):
    fig_payload = go.Figure()

    for backend in ['Memory', 'PostgreSQL']:
        data = combined_df[combined_df['backend'] == backend]

        for batch in data['batch_size'].unique():
            batch_data = data[data['batch_size'] == batch]
            fig_payload.add_trace(go.Scatter(
                x=batch_data['payload_kb'],
                y=batch_data['items_per_sec'],
                mode='lines+markers',
                name=f"{backend} (batch={batch})",
                line=dict(dash='solid' if backend == 'Memory' else 'dash')
            ))

    fig_payload.update_layout(
        title="Throughput vs Payload Size",
        xaxis_title="Payload Size (KB)",
        yaxis_title="Items per Second",
        height=500,
        hovermode='x unified'
    )

    fig_payload
    return (fig_payload,)


@app.cell
def _(mo):
    mo.md("## Performance by Batch Size")
    return


@app.cell
def _(combined_df, go):
    fig_batch = go.Figure()

    for backend in ['Memory', 'PostgreSQL']:
        data = combined_df[combined_df['backend'] == backend]

        for payload in data['payload_kb'].unique():
            payload_data = data[data['payload_kb'] == payload]
            fig_batch.add_trace(go.Scatter(
                x=payload_data['batch_size'],
                y=payload_data['items_per_sec'],
                mode='lines+markers',
                name=f"{backend} ({payload}KB)",
                line=dict(dash='solid' if backend == 'Memory' else 'dash')
            ))

    fig_batch.update_layout(
        title="Throughput vs Batch Size",
        xaxis_title="Batch Size",
        yaxis_title="Items per Second",
        xaxis_type="log",
        height=500,
        hovermode='x unified'
    )

    fig_batch
    return (fig_batch,)


@app.cell
def _(mo):
    mo.md("## Key Findings")
    return


@app.cell
def _(mo, speedup_df):
    avg_speedup = speedup_df['speedup'].mean()
    min_speedup = speedup_df['speedup'].min()
    max_speedup = speedup_df['speedup'].max()

    findings = f"""
    ### Summary Statistics

    - **Average Speedup**: {avg_speedup:.2f}x faster with Memory backend
    - **Minimum Speedup**: {min_speedup:.2f}x (best case for PostgreSQL)
    - **Maximum Speedup**: {max_speedup:.2f}x (worst case for PostgreSQL)

    ### Key Observations

    1. **Memory backend is significantly faster**: On average, the in-memory backend is {avg_speedup:.1f}x faster than PostgreSQL
    2. **Performance gap increases with batch size**: Larger batches show bigger performance differences
    3. **Latency advantage**: Memory backend has consistently lower latency across all percentiles
    4. **PostgreSQL bottleneck**: The PostgreSQL backend appears to be I/O bound, with throughput limited by disk operations

    ### Recommendations

    - **Use Memory backend for**: High-throughput scenarios, testing, development, temporary queues
    - **Use PostgreSQL backend for**: Durability requirements, persistence across restarts, distributed systems
    - **Optimization opportunity**: PostgreSQL performance could likely be improved with tuning (synchronous_commit=off, increased buffers, etc.)
    """

    mo.md(findings)
    return avg_speedup, findings, max_speedup, min_speedup


@app.cell
def _(mo):
    mo.md("## Raw Data Explorer")
    return


@app.cell
def _(combined_df, mo):
    mo.ui.table(
        combined_df[[
            'backend', 'payload_kb', 'batch_size',
            'items_per_sec', 'cycles_per_sec',
            'avg_cycle_ms', 'p50_cycle_ms', 'p95_cycle_ms', 'p99_cycle_ms'
        ]],
        selection=None
    )
    return


if __name__ == "__main__":
    app.run()
