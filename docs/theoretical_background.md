# Fundamentação Teórica: SagaIndexer Deep Dive

Este documento serve como material de apoio para a defesa da tese, detalhando as escolhas arquiteturais e os conceitos fundamentais do sistema.

## 1. Visão Geral da Arquitetura

O sistema utiliza uma topologia de microserviços onde a segurança e a performance são prioridades de primeira classe.

```mermaid
graph TD
    User((Usuário/Admin)) -->|HTTPS/JSON| Gateway[Gateway API]
    Gateway -->|gRPC + mTLS| Auth[Auth Service]
    Gateway -->|gRPC + mTLS| Tracker[Tracker Service]
    Gateway -->|gRPC + mTLS| Analytics[Analytics Service]
    
    subgraph "Camada de Segurança (Zero Trust)"
        Auth
        Tracker
        Analytics
    end
    
    Tracker -->|RPC| EthNode((Nó Ethereum))
    Tracker -->|Local| SQLite[(SQLite: Events)]
    Analytics -->|Cache| Redis[(Redis: Metrics)]
    Auth -->|Persistência| Postgres[(Postgres: Users)]
    
    Saga[Saga Orchestrator] -.->|Coordena| Tracker
    Saga -.->|Coordena| Analytics
```

---

## 2. O Padrão Saga (Orquestração)

Garante a consistência eventual em operações que envolvem múltiplos microserviços sem a necessidade de transações distribuídas pesadas (2PC).

```mermaid
sequenceDiagram
    participant T as Tracker
    participant S as Saga Orchestrator
    participant A as Analytics
    
    Note over T,A: Fluxo de Indexação (Sucesso)
    T->>S: Novo Bloco Detectado
    S->>T: Indexar Eventos (Local)
    T-->>S: OK (Eventos Salvos)
    S->>A: Atualizar Métricas (TWAP/Volume)
    A-->>S: OK (Cache Atualizado)
    
    Note over T,A: Cenário de Falha (Compensação)
    A--xS: Erro no Cálculo
    S->>T: Rollback/Marcar Bloco como Inválido
    T-->>S: Compensação Concluída
```

---

## 3. Segurança Zero-Trust com mTLS

Diferente do TLS tradicional (onde apenas o servidor prova sua identidade), o mTLS exige que ambos os lados apresentem certificados válidos.

```mermaid
sequenceDiagram
    participant A as Serviço A (Cliente)
    participant B as Serviço B (Servidor)
    
    Note over A,B: Handshake Mútuo
    A->>B: 1. Client Hello + Certificado Cliente
    B->>A: 2. Server Hello + Certificado Servidor
    
    Note over A,B: Ambos validam a identidade via CA Interna
    
    A->>B: 3. Canal gRPC Encriptado Estabelecido
```

---

## 4. JSON vs. Protocol Buffers (Empirismo)

Abaixo, a comparação de por que o Protobuf é **53,2% mais eficiente** em banda e **11,6x mais rápido** em processamento no SagaIndexer.

### Exemplo: Evento de Swap (Uniswap V3)

| Campo | JSON (Texto) | Protobuf (Binário) | Economia |
| :--- | :--- | :--- | :--- |
| **Identificador** | `"pool_address"` (14 bytes) | `tag: 1` (1 byte) | ~92% |
| **Bloco** | `"block_number": 19500` (22 bytes) | `tag: 2, varint: 19500` (3 bytes) | ~86% |
| **Metadados** | Chaves repetidas por msg | Somente valores binários | Alta |

> [!TIP]
> **Explicação Técnica**: O gRPC economiza recursos pois não realiza o parsing de strings (caro para CPU). Ele mapeia os bytes diretamente para estruturas de memória (Structs em Go), minimizando a latência.

---

## 5. Estratégia Híbrida de Persistência

Explicamos o uso de três bancos diferentes para otimizar o **Teorema CAP**:
1.  **PostgreSQL (Auth)**: Foco em **Consistência** e Relacionamentos.
2.  **SQLite (Tracker)**: Foco em **Localidade** e simplicidade para indexação massiva.
3.  **Redis (Analytics)**: Foco em **Performance** (baixa latência) para leitura de indicadores.
