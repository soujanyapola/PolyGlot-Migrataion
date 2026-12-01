# PolyGlot Migration

> A universal, extensible, plugin-based database migration framework written in Go.

PolyGlot Migration is a high-performance migration framework designed to move data between heterogeneous databases by converting source records into a **Universal Data Model (UDM)** before transforming and loading them into the target system.

The framework currently focuses on **Cloudant → PostgreSQL** migration and is designed to support additional databases such as MongoDB, MySQL, Oracle, SQL Server, Cassandra, DynamoDB, Elasticsearch, REST APIs, and file formats.

---

# Features

* Universal Data Model (UDM)
* Plugin-based source and target adapters
* Automatic schema discovery
* Nested JSON flattening
* Parent-child relationship detection
* Automatic PostgreSQL table generation
* Data type conversion
* Batch inserts
* Parallel processing
* Transaction support
* Configurable YAML migration rules
* Extensible transformation pipeline
* Incremental migration support (planned)

---

# Architecture

```text
                 +-------------------------+
                 |     Source Database     |
                 | Cloudant / MongoDB      |
                 +------------+------------+
                              |
                              v
                 +-------------------------+
                 |     Source Adapter      |
                 +------------+------------+
                              |
                              v
                 +-------------------------+
                 | Universal Data Model    |
                 | (Canonical JSON Record) |
                 +------------+------------+
                              |
                  +-----------+-----------+
                  |                       |
                  v                       v
        +------------------+    +------------------+
        | Schema Analyzer  |    | Mapping Engine   |
        | Type Inference   |    | YAML/JSON Rules  |
        +------------------+    +------------------+
                  \               /
                   \             /
                    v           v
                 +-------------------------+
                 | Transformation Pipeline |
                 | Flatten • Validate      |
                 | Type Conversion         |
                 +------------+------------+
                              |
                              v
                 +-------------------------+
                 | PostgreSQL Writer       |
                 | Batch Inserts           |
                 +------------+------------+
                              |
                              v
                 +-------------------------+
                 | PostgreSQL Database     |
                 +-------------------------+
```

---

# Migration Pipeline

```
Cloudant
    │
    ▼
Read Documents
    │
    ▼
Infer Schema
    │
    ▼
Generate Universal Data Model
    │
    ▼
Transform & Normalize
    │
    ▼
Generate Relational Tables
    │
    ▼
Batch Insert
    │
    ▼
PostgreSQL
```
---

# Universal Data Model

Every source record is first converted into a database-independent structure.

```go
type Record struct {
    Collection string
    ID         string
    Fields     map[string]any
    Children   []*Record
    Metadata   map[string]any
}
```

This enables migration between completely different database technologies.

---

# Configuration

```yaml
source:
  type: cloudant
  host: localhost
  port: 5984
  username: admin
  password: password
  database: users

target:
  type: postgres
  host: localhost
  port: 5432
  database: migration
  username: postgres
  password: postgres

migration:
  batchSize: 1000
  workers: 8
  inferSchema: true
  flattenNested: true
```

---

# Why PolyGlot Migration?

Traditional migration tools are tightly coupled to specific source and destination databases.

PolyGlot Migration introduces a **Universal Data Model (UDM)** that separates data extraction from transformation and loading. This architecture allows new databases to be supported by implementing lightweight adapters while reusing the same migration pipeline.

Key benefits include:

* Database-independent migration
* Modular architecture
* Automatic schema inference
* Extensible plugin system
* High-performance batch processing
* Reusable transformation pipeline

---

# Planned Database Support

### Source Databases

* Cloudant
* MongoDB
* PostgreSQL
* MySQL
* Oracle
* SQL Server
* Cassandra
* DynamoDB
* Elasticsearch
* REST APIs
* CSV / JSON / XML

### Target Databases

* PostgreSQL
* MySQL
* Oracle
* SQL Server
* MongoDB
* Cassandra
* DynamoDB
* Elasticsearch
* CSV / JSON / Parquet

---
