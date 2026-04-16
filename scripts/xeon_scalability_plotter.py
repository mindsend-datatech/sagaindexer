import pandas as pd
import matplotlib.pyplot as plt
import seaborn as sns
import numpy as np
import os
import re

# Estética Premium (PT-BR)
plt.rcParams.update({
    "font.family": "serif",
    "font.size": 12,
    "axes.titlesize": 18,
    "axes.labelsize": 14,
    "xtick.labelsize": 12,
    "ytick.labelsize": 12,
    "legend.fontsize": 12,
    "axes.grid": True,
    "grid.alpha": 0.3,
    "figure.facecolor": "white",
    "figure.dpi": 300,
    "savefig.dpi": 300,
})

def parse_scalability_results(file_path):
    data = []
    with open(file_path, 'r') as f:
        for line in f:
            if 'BenchmarkE2E_Parallel' in line:
                parts = line.split()
                name = parts[0]
                # Protocol
                protocol = "gRPC" if "GRPC" in name else "JSON"
                
                # Extract CPU count
                match = re.search(r'-(\d+)$', name)
                cpus = int(match.group(1)) if match else 1
                
                latency_ns = float(parts[2])
                rps = 1e9 / latency_ns
                
                data.append({'CPUs': cpus, 'Protocol': protocol, 'RPS': rps})
    return pd.DataFrame(data)

if __name__ == "__main__":
    df = parse_scalability_results('benchmark/results_scalability_xeon_full.txt')
    
    plt.figure(figsize=(12, 7))
    
    # Filter by protocol
    grpc_df = df[df['Protocol'] == 'gRPC'].sort_values('CPUs')
    json_df = df[df['Protocol'] == 'JSON'].sort_values('CPUs')
    
    # 1. gRPC Line (Matching original #2ecc71 Green and Square markers)
    plt.plot(grpc_df['CPUs'], grpc_df['RPS'], marker='s', markersize=8, linewidth=3, color='#2ecc71', label='gRPC + Decodificação Paralela')
    
    # 2. JSON Line (Matching original #e74c3c Red and Circle markers)
    plt.plot(json_df['CPUs'], json_df['RPS'], marker='o', markersize=8, linewidth=3, color='#e74c3c', label='JSON + Adaptador Sequencial')
    
    # 3. Linear Ideal line (proportional to 1-core result)
    one_core_rps = grpc_df[grpc_df['CPUs'] == 1]['RPS'].values[0]
    plt.plot(grpc_df['CPUs'], one_core_rps * grpc_df['CPUs'], linestyle='--', color='gray', alpha=0.5, label='Escalabilidade Ideal (Teórica)')
    
    plt.title("Escalabilidade Real: Intel Xeon (28 Cores)", pad=25)
    plt.xlabel("Número de Workers de Decodificação Paralela (Threads de CPU)")
    plt.ylabel("Transações por Segundo (TPS - Escala Logarítmica)")
    plt.yscale('log') # Transforma ordens de magnitude em distância visual linear
    plt.xticks(grpc_df['CPUs'])
    plt.legend()
    
    plt.tight_layout()
    plt.savefig('docs/04a_throughput_scalability_xeon_v2.png', dpi=300)
    print("Sucesso: docs/04a_throughput_scalability_xeon_v2.png gerado com Escala Logarítmica.")
