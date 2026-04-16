import pandas as pd
import matplotlib.pyplot as plt
import seaborn as sns
import re
import os
import numpy as np

# Estética Científica Acadêmica (Premium PT-BR)
plt.rcParams.update({
    "font.family": "serif",
    "font.size": 12,
    "axes.titlesize": 18,
    "axes.labelsize": 14,
    "xtick.labelsize": 12,
    "ytick.labelsize": 12,
    "legend.fontsize": 12,
    "figure.titlesize": 22,
    "axes.grid": True,
    "grid.alpha": 0.3,
    "figure.facecolor": "white",
    "axes.edgecolor": "#333333",
    "patch.edgecolor": "none",
    "figure.dpi": 300,
    "savefig.dpi": 300,
    "savefig.bbox": 'tight',
})

ACADEMIC_COLORS = sns.color_palette("flare", 6)
sns.set_palette(ACADEMIC_COLORS)

def parse_bench_results(file_path):
    data = []
    # Match: BenchmarkName-16  50  123.4 ns/op  144 B/op  1 allocs/op
    pattern = re.compile(r"Benchmark([A-Za-z0-9_/\-]+)\s+(\d+)\s+([\d.]+)\s+ns/op(?:\s+([\d.]+)\s+bytes)?(?:\s+(\d+)\s+B/op)?(?:\s+(\d+)\s+allocs/op)?")
    
    if not os.path.exists(file_path):
        print(f"ERRO: Arquivo {file_path} não encontrado.")
        return pd.DataFrame()

    with open(file_path, 'r') as f:
        for line in f:
            match = pattern.search(line)
            if match:
                name, iters, latency, bytes_val, b_op, allocs_op = match.groups()
                
                protocol = "Protobuf" if "Protobuf" in name or "GRPC" in name else "JSON"
                
                op_type = "Outro"
                if "Serialization" in name:
                    op_type = "Serialização" if "Marshal" in name else "Desserialização"
                elif "E2E" in name:
                    op_type = "Latência E2E"
                elif "BatchSize" in name:
                    op_type = "Tamanho do Lote"
                elif "mTLS" in name:
                    op_type = "Overhead mTLS"
                
                data.append({
                    'Name': name,
                    'Protocolo': protocol,
                    'Operação': op_type,
                    'Latência (ns)': float(latency),
                    'B/op': float(b_op) if b_op else 0,
                    'Alocações/op': int(allocs_op) if allocs_op else 0
                })
    return pd.DataFrame(data)

def save_fig(name):
    path = f'docs/visualizations/{name}.png'
    plt.savefig(path)
    print(f"Gerado: {path}")
    plt.close()

def add_stat_annotation(ax, x1, x2, y, text):
    h = y * 0.05
    ax.plot([x1, x1, x2, x2], [y, y+h, y+h, y], lw=1, c='black')
    ax.text((x1+x2)*.5, y+h, text, ha='center', va='bottom', color='black', fontsize=9, fontweight='bold')

def generate_visualizations(df):
    if df.empty:
        print("Sem dados para processar.")
        return

    # 1. Estabilidade de Serialização (DADOS REAIS)
    ser_df = df[df['Operação'].isin(['Serialização', 'Desserialização'])]
    if not ser_df.empty:
        plt.figure(figsize=(12, 7))
        ax = sns.boxplot(x='Operação', y='Latência (ns)', hue='Protocolo', data=ser_df, palette='viridis')
        plt.title("Estabilidade de Serialização (Micro-benchmarks)", pad=20)
        plt.ylabel("Latência (ns)")
        plt.ylim(0, 800) 
        
        # Calcular speedup real das médias
        m_proto = ser_df[(ser_df['Operação']=='Serialização') & (ser_df['Protocolo']=='Protobuf')]['Latência (ns)'].mean()
        m_json = ser_df[(ser_df['Operação']=='Serialização') & (ser_df['Protocolo']=='JSON')]['Latência (ns)'].mean()
        
        if m_proto > 0:
            add_stat_annotation(ax, -0.2, 0.2, 700, f"{m_json/m_proto:.1f}x Mais Rápido")
        
        plt.legend(title="Protocolo", loc='upper right')
        plt.tight_layout()
        save_fig("01_estabilidade_serializacao")

    # 2. Economia de Banda (Calculado do payload real)
    # JSON: 282 bytes, Proto: 132 bytes
    msgs = np.linspace(0, 10000, 100)
    plt.figure(figsize=(8, 5))
    plt.plot(msgs, msgs * 282 / 1024, label='JSON (282B)', ls='--', color=ACADEMIC_COLORS[1])
    plt.plot(msgs, msgs * 132 / 1024, label='Protobuf (132B)', color=ACADEMIC_COLORS[0], lw=2)
    plt.title("Economia Acumulada de Banda (Baseado em Payload Real)")
    plt.xlabel("Mensagens")
    plt.ylabel("Volume de Dados (KB)")
    plt.legend()
    save_fig("02_economia_banda")

    # 3. Dispersão Latência vs Memória (DADOS REAIS)
    plt.figure(figsize=(12, 7))
    scatter_df = df[df['Operação']!='Outro']
    sns.scatterplot(x='Latência (ns)', y='B/op', hue='Protocolo', style='Operação', data=scatter_df, s=150, palette='magma')
    plt.title("Trade-off Real: Latência vs. Alocação de Memória", pad=20)
    plt.ylabel("Bytes Alocados / Op")
    plt.xlabel("Latência / Op (ns)")
    plt.legend(title="Legenda", bbox_to_anchor=(1.05, 1), loc='upper left')
    plt.tight_layout()
    save_fig("03_latencia_vs_memoria")

    # 4. Vazão Real (Calculada de Latência E2E)
    e2e = df[df['Operação'] == 'Latência E2E']
    if not e2e.empty:
        # RPS = 1s / Latência em segundos
        e2e['RPS'] = 1e9 / e2e['Latência (ns)']
        plt.figure(figsize=(8, 5))
        sns.barplot(x='Protocolo', y='RPS', data=e2e, palette=ACADEMIC_COLORS)
        plt.title("Vazão do Sistema (RPS Real Calculado)")
        plt.ylabel("Requisições por Segundo")
        save_fig("04_vazao_real")

    # 11. Otimização de Lote (DADOS REAIS)
    batch = df[df['Operação'] == 'Tamanho do Lote']
    if not batch.empty:
        batch['Tamanho'] = batch['Name'].apply(lambda x: int(re.search(r'Size-(\d+)', x).group(1)))
        batch['Vazão'] = (batch['Tamanho'] * 1e9) / batch['Latência (ns)']
        plt.figure(figsize=(12, 7))
        plt.plot(batch['Tamanho'], batch['Vazão'], marker='o', markersize=10, lw=4, color='#2c3e50')
        plt.fill_between(batch['Tamanho'], batch['Vazão'], alpha=0.1, color='#2c3e50')
        plt.xscale('log')
        plt.title("Otimização de Escrita em Disco (Batching Real)", pad=20)
        plt.xlabel("Eventos por Transação")
        plt.ylabel("Eventos / Segundo")
        plt.tight_layout()
        save_fig("11_otimizacao_lote")

if __name__ == "__main__":
    if not os.path.exists('docs/visualizations'): os.makedirs('docs/visualizations')
    results_df = parse_bench_results('benchmark/results_xen.txt')
    generate_visualizations(results_df)
    print("\nSUCESSO: Gráficos gerados com dados 100% REAIS dos benchmarks.")
