#!/usr/bin/env python3
"""
Benchmark Results Visualization Script
Generates comprehensive charts from benchmark comparison results
"""

import matplotlib.pyplot as plt
import numpy as np
import pandas as pd
import seaborn as sns
from pathlib import Path
import re
import argparse

# Set style for better-looking plots
plt.style.use('seaborn-v0_8')
sns.set_palette("husl")

def parse_benchmark_file(filename):
    """Parse the benchmark results file and extract data"""
    # Check if it's a JSON file (statistical results)
    if filename.endswith('.json'):
        return parse_statistical_json(filename)
    
    # Otherwise parse text format
    data = []
    current_algorithm = None
    
    with open(filename, 'r') as f:
        lines = f.readlines()
    
    for line in lines:
        line = line.strip()
        
        # Detect algorithm section
        if line.endswith('Algorithm Results:'):
            current_algorithm = line.split()[0].lower()
            continue
        
        # Parse benchmark data lines
        if current_algorithm and line and not line.startswith('-') and not line.startswith('='):
            # Match pattern: BenchmarkName ns/op B/op allocs/op
            match = re.match(r'(\w+)\s+([\d.]+)\s+ns/op\s+(\d+)\s+B/op\s+(\d+)\s+allocs/op', line)
            if match:
                benchmark_name = match.group(1)
                ns_per_op = float(match.group(2))
                bytes_per_op = int(match.group(3))
                allocs_per_op = int(match.group(4))
                
                data.append({
                    'algorithm': current_algorithm,
                    'benchmark': benchmark_name,
                    'ns_per_op': ns_per_op,
                    'bytes_per_op': bytes_per_op,
                    'allocs_per_op': allocs_per_op,
                    'ns_per_op_std': 0,  # No std dev for non-statistical data
                    'ns_per_op_ci95': 0,
                })
    
    return pd.DataFrame(data)

def parse_statistical_json(filename):
    """Parse JSON file with statistical benchmark results"""
    import json
    data = []
    
    with open(filename, 'r') as f:
        results = json.load(f)
    
    for result in results:
        # Calculate CI95 half-width (error bar size)
        ns_mean = result['ns_per_op']['mean']
        ns_ci95_upper = result['ns_per_op']['ci95_upper']
        ns_ci95_half = (ns_ci95_upper - ns_mean)
        
        bytes_mean = result['bytes_per_op']['mean']
        bytes_ci95_upper = result['bytes_per_op']['ci95_upper']
        bytes_ci95_half = (bytes_ci95_upper - bytes_mean)
        
        allocs_mean = result['allocs_per_op']['mean']
        allocs_ci95_upper = result['allocs_per_op']['ci95_upper']
        allocs_ci95_half = (allocs_ci95_upper - allocs_mean)
        
        data.append({
            'algorithm': result['algorithm'],
            'benchmark': result['name'],
            'ns_per_op': ns_mean,
            'bytes_per_op': bytes_mean,
            'allocs_per_op': allocs_mean,
            'ns_per_op_std': result['ns_per_op']['std_dev'],
            'ns_per_op_ci95': ns_ci95_half,  # Half-width for error bars
            'bytes_per_op_std': result['bytes_per_op']['std_dev'],
            'bytes_per_op_ci95': bytes_ci95_half,
            'allocs_per_op_std': result['allocs_per_op']['std_dev'],
            'allocs_per_op_ci95': allocs_ci95_half,
            'sample_size': result['ns_per_op']['sample_size'],
        })
    
    return pd.DataFrame(data)

def normalize_benchmark_names(df):
    """Normalize benchmark names for better comparison"""
    def normalize_name(name):
        # Remove algorithm-specific suffixes
        name = re.sub(r'(SpaceSaving|TopK|Naive|CountMinSketch)$', '', name)
        
        # Group similar operations
        if 'Login' in name and 'Concurrent' not in name:
            return 'Login Route'
        elif 'TopUsers' in name and 'Concurrent' not in name:
            return 'Top Users Route'
        elif 'Query' in name and 'Concurrent' not in name:
            return 'Query Route'
        elif 'Concurrent' in name:
            return 'Concurrent Operations'
        elif 'Memory' in name:
            return 'Memory Usage'
        elif 'HighConcurrency' in name:
            return 'High Concurrency'
        elif 'Scaling' in name or 'DataSize' in name:
            return 'Scaling Performance'
        elif 'Update' in name:
            return 'Update Operation'
        elif 'GetTopK' in name:
            return 'Get Top-K'
        else:
            return name
    
    df['normalized_benchmark'] = df['benchmark'].apply(normalize_name)
    return df

def create_performance_comparison_chart(df, output_dir):
    """Create a performance comparison chart (ns/op)"""
    # Filter for common benchmarks across algorithms
    common_benchmarks = df.groupby('normalized_benchmark')['algorithm'].nunique()
    common_benchmarks = common_benchmarks[common_benchmarks > 1].index.tolist()
    
    filtered_df = df[df['normalized_benchmark'].isin(common_benchmarks)]
    
    if filtered_df.empty:
        print("No common benchmarks found for comparison")
        return
    
    # Aggregate duplicate entries - check if we have statistical data
    has_stats = 'ns_per_op_ci95' in filtered_df.columns
    
    if has_stats:
        # For statistical data, aggregate means and combine CI95 errors
        aggregated_df = filtered_df.groupby(['normalized_benchmark', 'algorithm']).agg({
            'ns_per_op': 'mean',
            'ns_per_op_ci95': lambda x: np.sqrt(np.sum(x**2)) / len(x),  # Combine error bars
            'bytes_per_op': 'mean',
            'bytes_per_op_ci95': lambda x: np.sqrt(np.sum(x**2)) / len(x),
            'allocs_per_op': 'mean',
            'allocs_per_op_ci95': lambda x: np.sqrt(np.sum(x**2)) / len(x),
        }).reset_index()
    else:
        # For non-statistical data, just take mean
        aggregated_df = filtered_df.groupby(['normalized_benchmark', 'algorithm']).agg({
            'ns_per_op': 'mean',
            'bytes_per_op': 'mean',
            'allocs_per_op': 'mean'
        }).reset_index()
        aggregated_df['ns_per_op_ci95'] = 0
    
    # Create pivot tables
    pivot_data = aggregated_df.pivot(index='normalized_benchmark', columns='algorithm', values='ns_per_op')
    if has_stats:
        pivot_errors = aggregated_df.pivot(index='normalized_benchmark', columns='algorithm', values='ns_per_op_ci95')
    else:
        pivot_errors = None
    
    # Create the plot
    fig, ax = plt.subplots(figsize=(12, 8))
    
    # Create grouped bar chart
    x = np.arange(len(pivot_data.index))
    num_algorithms = len(pivot_data.columns)
    width = 0.8 / num_algorithms  # Adjust width based on number of algorithms
    algorithms = pivot_data.columns.tolist()
    
    colors = ['#FF6B6B', '#4ECDC4', '#45B7D1', '#96CEB4', '#FECA57', '#48DBFB']
    
    for i, algorithm in enumerate(algorithms):
        values = pivot_data[algorithm].values
        errors = pivot_errors[algorithm].values if pivot_errors is not None else None
        
        # Create bars with error bars if available
        if errors is not None and np.any(errors > 0):
            bars = ax.bar(x + i * width, values, width, 
                         yerr=errors,
                         label=algorithm.title(), 
                         color=colors[i % len(colors)], 
                         alpha=0.8,
                         capsize=4,
                         error_kw={'elinewidth': 1.5, 'capthick': 1.5, 'alpha': 0.7})
        else:
            bars = ax.bar(x + i * width, values, width, 
                         label=algorithm.title(), 
                         color=colors[i % len(colors)], 
                         alpha=0.8)
        
        # Add value labels on bars
        for j, bar in enumerate(bars):
            height = bar.get_height()
            if not np.isnan(height):
                error_text = ""
                if errors is not None and not np.isnan(errors[j]) and errors[j] > 0:
                    error_text = f"\n±{errors[j]:.0f}"
                ax.text(bar.get_x() + bar.get_width()/2., height + (errors[j] if errors is not None and not np.isnan(errors[j]) else 0),
                       f'{height:.0f}{error_text}', ha='center', va='bottom', fontsize=8)
    
    ax.set_xlabel('Benchmark Type', fontsize=12, fontweight='bold')
    ax.set_ylabel('Time (ns/op)', fontsize=12, fontweight='bold')
    title = 'Performance Comparison: Time per Operation'
    if has_stats:
        title += ' (Error bars: 95% CI)'
    ax.set_title(title, fontsize=14, fontweight='bold')
    ax.set_xticks(x + width * (num_algorithms - 1) / 2)
    ax.set_xticklabels(pivot_data.index, rotation=45, ha='right')
    ax.legend()
    ax.grid(True, alpha=0.3)
    
    plt.tight_layout()
    plt.savefig(output_dir / 'performance_comparison.png', dpi=300, bbox_inches='tight')
    plt.close()

def create_memory_usage_chart(df, output_dir):
    """Create memory usage comparison chart"""
    has_stats = 'bytes_per_op_ci95' in df.columns
    
    if has_stats:
        aggregated_df = df.groupby(['normalized_benchmark', 'algorithm']).agg({
            'bytes_per_op': 'mean',
            'bytes_per_op_ci95': lambda x: np.sqrt(np.sum(x**2)) / len(x),
            'allocs_per_op': 'mean',
            'allocs_per_op_ci95': lambda x: np.sqrt(np.sum(x**2)) / len(x),
        }).reset_index()
    else:
        aggregated_df = df.groupby(['normalized_benchmark', 'algorithm']).agg({
            'bytes_per_op': 'mean',
            'allocs_per_op': 'mean'
        }).reset_index()
        aggregated_df['bytes_per_op_ci95'] = 0
        aggregated_df['allocs_per_op_ci95'] = 0
    
    fig, (ax1, ax2) = plt.subplots(1, 2, figsize=(15, 6))
    
    # Bytes per operation
    pivot_bytes = aggregated_df.pivot(index='normalized_benchmark', columns='algorithm', values='bytes_per_op')
    if has_stats:
        pivot_bytes_err = aggregated_df.pivot(index='normalized_benchmark', columns='algorithm', values='bytes_per_op_ci95')
    else:
        pivot_bytes_err = None
    
    num_algos = len(pivot_bytes.columns)
    colors_list = ['#FF6B6B', '#4ECDC4', '#45B7D1', '#96CEB4', '#FECA57', '#48DBFB'][:num_algos]
    
    x = np.arange(len(pivot_bytes.index))
    width = 0.8 / num_algos
    for i, algo in enumerate(pivot_bytes.columns):
        values = pivot_bytes[algo].values
        errors = pivot_bytes_err[algo].values if pivot_bytes_err is not None else None
        if errors is not None and np.any(errors > 0):
            ax1.bar(x + i * width, values, width, yerr=errors, label=algo.title(),
                   color=colors_list[i], capsize=3, error_kw={'alpha': 0.7})
        else:
            ax1.bar(x + i * width, values, width, label=algo.title(), color=colors_list[i])
    
    ax1.set_title('Memory Usage: Bytes per Operation' + (' (Error bars: 95% CI)' if has_stats else ''), 
                 fontsize=12, fontweight='bold')
    ax1.set_ylabel('Bytes per Operation', fontsize=11)
    ax1.set_xticks(x + width * (num_algos - 1) / 2)
    ax1.set_xticklabels(pivot_bytes.index, rotation=45, ha='right')
    ax1.legend(title='Algorithm')
    ax1.grid(True, alpha=0.3)
    
    # Allocations per operation
    pivot_allocs = aggregated_df.pivot(index='normalized_benchmark', columns='algorithm', values='allocs_per_op')
    if has_stats:
        pivot_allocs_err = aggregated_df.pivot(index='normalized_benchmark', columns='algorithm', values='allocs_per_op_ci95')
    else:
        pivot_allocs_err = None
    
    for i, algo in enumerate(pivot_allocs.columns):
        values = pivot_allocs[algo].values
        errors = pivot_allocs_err[algo].values if pivot_allocs_err is not None else None
        if errors is not None and np.any(errors > 0):
            ax2.bar(x + i * width, values, width, yerr=errors, label=algo.title(),
                   color=colors_list[i], capsize=3, error_kw={'alpha': 0.7})
        else:
            ax2.bar(x + i * width, values, width, label=algo.title(), color=colors_list[i])
    
    ax2.set_title('Memory Usage: Allocations per Operation' + (' (Error bars: 95% CI)' if has_stats else ''), 
                 fontsize=12, fontweight='bold')
    ax2.set_ylabel('Allocations per Operation', fontsize=11)
    ax2.set_xticks(x + width * (num_algos - 1) / 2)
    ax2.set_xticklabels(pivot_allocs.index, rotation=45, ha='right')
    ax2.legend(title='Algorithm')
    ax2.grid(True, alpha=0.3)
    
    plt.tight_layout()
    plt.savefig(output_dir / 'memory_usage_comparison.png', dpi=300, bbox_inches='tight')
    plt.close()

def create_algorithm_overview_chart(df, output_dir):
    """Create an overview chart showing all metrics for each algorithm"""
    fig, axes = plt.subplots(2, 2, figsize=(16, 12))
    fig.suptitle('Algorithm Performance Overview', fontsize=16, fontweight='bold')
    
    algorithms = df['algorithm'].unique()
    colors = ['#FF6B6B', '#4ECDC4', '#45B7D1', '#96CEB4', '#FECA57', '#48DBFB']
    
    # Performance (ns/op) by algorithm
    ax1 = axes[0, 0]
    for i, algo in enumerate(algorithms):
        algo_data = df[df['algorithm'] == algo]
        ax1.bar(range(len(algo_data)), algo_data['ns_per_op'], 
               label=algo.title(), alpha=0.7, color=colors[i % len(colors)])
    ax1.set_title('Performance (ns/op)', fontweight='bold')
    ax1.set_ylabel('Time (ns/op)')
    ax1.legend()
    ax1.grid(True, alpha=0.3)
    
    # Memory usage (bytes) by algorithm
    ax2 = axes[0, 1]
    for i, algo in enumerate(algorithms):
        algo_data = df[df['algorithm'] == algo]
        ax2.bar(range(len(algo_data)), algo_data['bytes_per_op'], 
               label=algo.title(), alpha=0.7, color=colors[i % len(colors)])
    ax2.set_title('Memory Usage (B/op)', fontweight='bold')
    ax2.set_ylabel('Bytes per Operation')
    ax2.legend()
    ax2.grid(True, alpha=0.3)
    
    # Allocations by algorithm
    ax3 = axes[1, 0]
    for i, algo in enumerate(algorithms):
        algo_data = df[df['algorithm'] == algo]
        ax3.bar(range(len(algo_data)), algo_data['allocs_per_op'], 
               label=algo.title(), alpha=0.7, color=colors[i % len(colors)])
    ax3.set_title('Allocations (allocs/op)', fontweight='bold')
    ax3.set_ylabel('Allocations per Operation')
    ax3.legend()
    ax3.grid(True, alpha=0.3)
    
    # Summary statistics
    ax4 = axes[1, 1]
    summary_stats = df.groupby('algorithm').agg({
        'ns_per_op': 'mean',
        'bytes_per_op': 'mean',
        'allocs_per_op': 'mean'
    }).round(1)
    
    # Normalize for radar chart
    normalized_stats = summary_stats.div(summary_stats.max())
    
    # Create a simple bar chart instead of radar
    x_pos = np.arange(len(algorithms))
    width = 0.25
    
    ax4.bar(x_pos - width, normalized_stats['ns_per_op'], width, 
           label='Avg Time (normalized)', alpha=0.7)
    ax4.bar(x_pos, normalized_stats['bytes_per_op'], width, 
           label='Avg Memory (normalized)', alpha=0.7)
    ax4.bar(x_pos + width, normalized_stats['allocs_per_op'], width, 
           label='Avg Allocs (normalized)', alpha=0.7)
    
    ax4.set_title('Normalized Average Performance', fontweight='bold')
    ax4.set_ylabel('Normalized Score (0-1)')
    ax4.set_xticks(x_pos)
    ax4.set_xticklabels([algo.title() for algo in algorithms])
    ax4.legend()
    ax4.grid(True, alpha=0.3)
    
    plt.tight_layout()
    plt.savefig(output_dir / 'algorithm_overview.png', dpi=300, bbox_inches='tight')
    plt.close()

def create_detailed_heatmap(df, output_dir):
    """Create a heatmap showing all benchmark results"""
    # Aggregate duplicate entries
    aggregated_df = df.groupby(['benchmark', 'algorithm']).agg({
        'ns_per_op': 'mean',
        'bytes_per_op': 'mean',
        'allocs_per_op': 'mean'
    }).reset_index()
    
    # Create pivot table with all data
    pivot_data = aggregated_df.pivot(index='benchmark', columns='algorithm', values='ns_per_op')
    
    # Create the heatmap
    fig, ax = plt.subplots(figsize=(10, 12))
    
    # Use log scale for better visualization
    pivot_data_log = np.log10(pivot_data + 1)  # +1 to handle zeros
    
    sns.heatmap(pivot_data_log, annot=True, fmt='.2f', cmap='YlOrRd', 
                ax=ax, cbar_kws={'label': 'log10(ns/op + 1)'})
    
    ax.set_title('Performance Heatmap (Log Scale)', fontsize=14, fontweight='bold')
    ax.set_xlabel('Algorithm', fontsize=12, fontweight='bold')
    ax.set_ylabel('Benchmark', fontsize=12, fontweight='bold')
    
    plt.tight_layout()
    plt.savefig(output_dir / 'performance_heatmap.png', dpi=300, bbox_inches='tight')
    plt.close()

def create_speedup_analysis(df, output_dir):
    """Create speedup analysis comparing algorithms to baseline"""
    # Use naive as baseline if available, otherwise use the slowest
    if 'naive' in df['algorithm'].values:
        baseline = 'naive'
    else:
        # Find the algorithm with highest average performance
        avg_perf = df.groupby('algorithm')['ns_per_op'].mean()
        baseline = avg_perf.idxmax()
    
    # Filter for common benchmarks
    common_benchmarks = df.groupby('normalized_benchmark')['algorithm'].nunique()
    common_benchmarks = common_benchmarks[common_benchmarks > 1].index.tolist()
    
    filtered_df = df[df['normalized_benchmark'].isin(common_benchmarks)]
    
    if filtered_df.empty:
        return
    
    # Aggregate duplicate entries
    aggregated_df = filtered_df.groupby(['normalized_benchmark', 'algorithm']).agg({
        'ns_per_op': 'mean',
        'bytes_per_op': 'mean',
        'allocs_per_op': 'mean'
    }).reset_index()
    
    # Calculate speedup
    speedup_data = []
    for benchmark in common_benchmarks:
        benchmark_data = aggregated_df[aggregated_df['normalized_benchmark'] == benchmark]
        baseline_data = benchmark_data[benchmark_data['algorithm'] == baseline]
        
        if baseline_data.empty:
            continue
            
        baseline_time = baseline_data['ns_per_op'].iloc[0]
        
        for _, row in benchmark_data.iterrows():
            if row['algorithm'] != baseline:
                speedup = baseline_time / row['ns_per_op']
                speedup_data.append({
                    'benchmark': benchmark,
                    'algorithm': row['algorithm'],
                    'speedup': speedup
                })
    
    if not speedup_data:
        return
    
    speedup_df = pd.DataFrame(speedup_data)
    
    # Create speedup chart
    fig, ax = plt.subplots(figsize=(12, 8))
    
    pivot_speedup = speedup_df.pivot(index='benchmark', columns='algorithm', values='speedup')
    num_algos = len(pivot_speedup.columns)
    colors_list = ['#FF6B6B', '#4ECDC4', '#45B7D1', '#96CEB4', '#FECA57', '#48DBFB'][:num_algos]
    pivot_speedup.plot(kind='bar', ax=ax, color=colors_list)
    
    ax.set_title(f'Performance Speedup vs {baseline.title()} Algorithm', fontsize=14, fontweight='bold')
    ax.set_ylabel('Speedup Factor', fontsize=12, fontweight='bold')
    ax.set_xlabel('Benchmark Type', fontsize=12, fontweight='bold')
    ax.axhline(y=1, color='red', linestyle='--', alpha=0.7, label='Baseline')
    ax.tick_params(axis='x', rotation=45)
    ax.legend()
    ax.grid(True, alpha=0.3)
    
    # Add value labels on bars
    for container in ax.containers:
        ax.bar_label(container, fmt='%.1fx', rotation=90, padding=3)
    
    plt.tight_layout()
    plt.savefig(output_dir / 'speedup_analysis.png', dpi=300, bbox_inches='tight')
    plt.close()

def main():
    parser = argparse.ArgumentParser(description='Visualize benchmark results')
    parser.add_argument('input_file', help='Path to benchmark results file')
    parser.add_argument('--output-dir', '-o', default='benchmark_charts', 
                       help='Output directory for charts')
    
    args = parser.parse_args()
    
    # Create output directory
    output_dir = Path(args.output_dir)
    output_dir.mkdir(exist_ok=True)
    
    print(f"📊 Parsing benchmark results from {args.input_file}")
    
    # Parse the benchmark file
    df = parse_benchmark_file(args.input_file)
    
    if df.empty:
        print("❌ No benchmark data found in the file")
        return
    
    print(f"✅ Found {len(df)} benchmark results for {df['algorithm'].nunique()} algorithms")
    
    # Normalize benchmark names
    df = normalize_benchmark_names(df)
    
    print("🎨 Generating charts...")
    
    # Create all charts
    create_performance_comparison_chart(df, output_dir)
    print("   ✅ Performance comparison chart")
    
    create_memory_usage_chart(df, output_dir)
    print("   ✅ Memory usage charts")
    
    create_algorithm_overview_chart(df, output_dir)
    print("   ✅ Algorithm overview chart")
    
    create_detailed_heatmap(df, output_dir)
    print("   ✅ Performance heatmap")
    
    create_speedup_analysis(df, output_dir)
    print("   ✅ Speedup analysis chart")
    
    print(f"\n🎉 All charts saved to {output_dir}/")
    print("\nGenerated files:")
    for chart_file in output_dir.glob("*.png"):
        print(f"   📈 {chart_file.name}")

if __name__ == "__main__":
    main() 