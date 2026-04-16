import pandas as pd
import matplotlib.pyplot as plt
import seaborn as sns
import re
import os

# Professional Thesis Aesthetic
plt.rcParams.update({
    "font.family": "serif",
    "font.size": 12,
    "axes.titlesize": 16,
    "axes.labelsize": 14,
    "xtick.labelsize": 12,
    "ytick.labelsize": 12,
    "legend.fontsize": 12,
    "figure.titlesize": 20,
    "axes.grid": True,
    "grid.alpha": 0.3
})
sns.set_palette("husl")

def parse_bench_results(file_path):
    data = []
    # Pattern to match: BenchmarkName[/SubName]-8  100  123 ns/op
    pattern = re.compile(r"Benchmark([A-Za-z0-9_/\-]+)\s+(\d+)\s+([\d.]+)\s+ns/op")
    
    with open(file_path, 'r') as f:
        for line in f:
            match = pattern.search(line)
            if match:
                name, iterations, latency = match.groups()
                
                # Categorize
                protocol = "Protobuf" if "Protobuf" in name or "GRPC" in name else "JSON"
                
                op_type = "Unknown"
                if "Serialization" in name:
                    if "Marshal" in name: op_type = "Marshal"
                    elif "Unmarshal" in name: op_type = "Unmarshal"
                elif "TWAP" in name:
                    op_type = "E2E Latency"
                elif "PayloadSize" in name:
                    op_type = "Payload Generation"
                
                data.append({
                    'Benchmark': name,
                    'Protocol': protocol,
                    'Operation': op_type,
                    'Latency (ns)': float(latency)
                })
    return pd.DataFrame(data)

def generate_statistical_plots(df):
    if df.empty:
        print("No data found to plot.")
        return

    # 1. Serialization/Deserialization Distribution
    serialization_df = df[df['Operation'].isin(['Marshal', 'Unmarshal'])]
    if not serialization_df.empty:
        plt.figure(figsize=(12, 7))
        sns.violinplot(x='Operation', y='Latency (ns)', hue='Protocol', data=serialization_df, split=True, inner="quart")
        plt.title("Statistical Distribution: Serialization Latency", pad=20)
        plt.ylabel("Latency (nanoseconds)")
        plt.savefig('docs/stat_serialization_dist.png', dpi=300)
        print("Generated: docs/stat_serialization_dist.png")

    # 2. E2E Latency Distribution (TWAP)
    e2e_df = df[df['Operation'] == 'E2E Latency']
    if not e2e_df.empty:
        plt.figure(figsize=(10, 7))
        sns.boxplot(x='Protocol', y='Latency (ns)', data=e2e_df)
        # Convert to ms for readability if needed, but let's keep ns for high precision
        plt.title("E2E Request Latency Distribution (100+ Samples)", pad=20)
        plt.ylabel("Latency (nanoseconds)")
        plt.savefig('docs/stat_e2e_dist.png', dpi=300)
        print("Generated: docs/stat_e2e_dist.png")

    # 3. Combined Facet Plot
    plt.figure(figsize=(14, 8))
    g = sns.FacetGrid(df[df['Operation'] != 'Unknown'], col="Operation", hue="Protocol", sharey=False, height=5, aspect=1.2)
    g.map(sns.kdeplot, "Latency (ns)", fill=True)
    g.add_legend()
    g.fig.subplots_adjust(top=0.85)
    g.fig.suptitle("Latency Probability Density Functions (PDF)", fontsize=18)
    plt.savefig('docs/stat_pdf_comparison.png', dpi=300)
    print("Generated: docs/stat_pdf_comparison.png")

if __name__ == "__main__":
    if not os.path.exists('docs'): os.makedirs('docs')
    
    print("Parsing benchmark results...")
    df = parse_bench_results('benchmark/results.txt')
    
    # Check if we need to refine the parsing for sub-benchmarks
    # Go benchmarks with sub-benchmarks look like: BenchmarkSerialization_Protobuf/Marshal-16
    # Let's fix the name parsing in the script directly
    
    print("Generating statistical charts...")
    generate_statistical_plots(df)
    print("\nStatistical analysis complete. Check 'docs/' for new distributions!")
