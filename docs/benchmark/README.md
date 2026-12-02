# Database Testing & Benchmark Documentation

This document describes the database testing methodology, benchmark dataset, indexing strategy, PostgreSQL query execution plans, and performance analysis for the Kumparan Backend Engineer Assessment.

## 1. Testing Overview

Database performance evaluation was conducted using PostgreSQL with a benchmark dataset containing **1,000,000 articles**.

The objective is to evaluate query execution performance under different data retrieval scenarios and analyze how PostgreSQL utilizes database indexes.

Four benchmark scenarios were evaluated:

1. Unfiltered article listing.
2. Filtering articles by an author with a large number of articles.
3. Filtering articles by a long-tail author.
4. Keyword search across article titles and content.

All query execution plans were collected from a local PostgreSQL database.

## 2. Database Schema

The database consists of two primary tables.

### 2.1 authors

| Column | Data Type | Description |
|---|---|---|
| id | TEXT | Primary key |
| name | TEXT | Author name |

### 2.2 articles_kd7

| Column | Data Type | Description |
|---|---|---|
| id | TEXT | Primary key |
| author_id | TEXT | Foreign key referencing `authors.id` |
| title | TEXT | Article title |
| body | TEXT | Article content |
| created_at | TIMESTAMPTZ | Article creation timestamp |

### 2.3 Relationships

- One author can have multiple articles.
- Each article belongs to one author.
- The relationship is established through `articles_kd7.author_id` referencing `authors.id`.

## 3. Benchmark Dataset

The benchmark dataset contains:

- Total articles: **1,000,000**
- Total authors: **10**

### 3.1 Article Distribution

| Author ID | Author Name | Article Count |
|---|---|---:|
| 001 | Budi Santoso | 300,000 |
| 002 | Budi Santoso | 100,000 |
| 003 | Siti Aminah | 100,000 |
| 004 | Andi Wijaya | 100,000 |
| 005 | Rina Putri | 80,000 |
| 006 | Dedi Saputra | 70,000 |
| 007 | Agus Setiawan | 60,000 |
| 008 | Maya Sari | 60,000 |
| 009 | Fajar Nugraha | 50,000 |
| 010 | Dewi Lestari | 80,000 |
| **Total** | | **1,000,000** |

Two authors intentionally share the same name, `Budi Santoso`, to test how the application handles duplicate author names.

The dataset contains article content written in Indonesian and English.

## 4. Database Index Strategy

The following indexes are available in the database:

| Index Name | Columns | Purpose |
|---|---|---|
| articles_kd7_pkey | id | Article lookup by primary key |
| idx_articles_created_id | created_at DESC, id DESC | Article listing and sorting |
| idx_articles_author_created_id | author_id, created_at DESC, id DESC | Author filtering and chronological sorting |
| authors_pkey | id | Author lookup by primary key |
| idx_authors_name | name | Author name lookup |

The composite index `idx_articles_author_created_id` supports filtering articles by `author_id` while maintaining the requested chronological order.

## 5. Benchmark Methodology

Query execution plans were collected using PostgreSQL:

```sql
EXPLAIN (ANALYZE, BUFFERS)
```

### 5.1 Benchmark Configuration

| Parameter | Configuration |
|---|---|
| Dataset | 1,000,000 articles |
| Pagination | LIMIT 10, OFFSET 0 |
| Article ordering | created_at DESC, id DESC |
| Author relationship | JOIN articles_kd7 and authors |
| Database | PostgreSQL |
| Execution plan | EXPLAIN (ANALYZE, BUFFERS) |

### 5.2 Performance Metrics

The following metrics were observed:

- **Planning Time:** Time required by PostgreSQL to generate the query execution plan.
- **Execution Time:** Time required to execute the query.
- **Scan Strategy:** Strategy used to retrieve records from database tables.
- **Join Strategy:** Strategy used to combine records from related tables.
- **Shared Buffer Activity:** Database buffer reads and cache hits during query execution.

## 6. Benchmark Environment

The benchmark was conducted using the following local machine specifications.

| Component | Specification |
|---|---|
| Operating System | Windows |
| CPU | 12th Gen Intel(R) Core(TM) i5-12450HX (2.40 GHz) |
| RAM | 12.0 GB |
| Storage | 512 GB |
| PostgreSQL Version | PostgreSQL 18.0 |
| Database | be_test_kumparan |
| Database Size | Approximately 647 MB |

## 7. Benchmark Results

### 7.1 Performance Summary

| Scenario | Execution Time | Primary Index |
|---|---:|---|
| Unfiltered article listing | 0.265 ms | idx_articles_created_id |
| Large author filtering | 4.728 ms | idx_articles_author_created_id |
| Long-tail author filtering | 22.792 ms | idx_articles_author_created_id |
| Keyword search | 0.426 ms | idx_articles_created_id |

### 7.2 Scenario 1 — Unfiltered Article Listing

**Objective:** Retrieve the 10 most recent articles without applying any filters.

#### SQL Query

```sql
EXPLAIN (ANALYZE, BUFFERS)
SELECT
    ar.id,
    ar.title,
    ar.body,
    ar.created_at,
    a.id AS author_id,
    a.name AS author_name
FROM articles_kd7 ar
JOIN authors a ON a.id = ar.author_id
ORDER BY ar.created_at DESC, ar.id DESC
LIMIT 10 OFFSET 0;
```

#### Actual Execution Plan

```text
Limit  (cost=0.58..3.07 rows=10 width=327) (actual time=0.084..0.193 rows=10.00 loops=1)
  Buffers: shared hit=29
  ->  Nested Loop  (cost=0.58..248093.11 rows=999997 width=327) (actual time=0.083..0.189 rows=10.00 loops=1)
        Buffers: shared hit=29
        ->  Index Scan using idx_articles_created_id on articles_kd7 ar  (cost=0.42..223108.35 rows=999997 width=300) (actual time=0.034..0.052 rows=10.00 loops=1)
              Index Searches: 1
              Buffers: shared hit=13
        ->  Memoize  (cost=0.16..0.18 rows=1 width=64) (actual time=0.011..0.012 rows=1.00 loops=10)
              Cache Key: ar.author_id
              Cache Mode: logical
              Hits: 2  Misses: 8  Evictions: 0  Overflows: 0  Memory Usage: 2kB
              Buffers: shared hit=16
              ->  Index Scan using authors_pkey on authors a  (cost=0.15..0.17 rows=1 width=64) (actual time=0.009..0.009 rows=1.00 loops=8)
                    Index Cond: (id = ar.author_id)
                    Index Searches: 8
                    Buffers: shared hit=16
Planning Time: 0.514 ms
Execution Time: 0.265 ms
```

#### Performance Metrics

| Metric | Result |
|---|---:|
| Planning Time | 0.514 ms |
| Execution Time | 0.265 ms |
| Shared Buffer Hits | 29 |

#### Execution Plan Analysis

- PostgreSQL uses `idx_articles_created_id`.
- `Index Scan` retrieves the latest articles according to the requested ordering.
- `Nested Loop` combines article records with author information.
- `Memoize` reduces repeated author lookups by temporarily caching query results.

**Benchmark Evidence:** `benchmark/01-unfiltered-list.png`

---

### 7.3 Scenario 2 — Large Author Filtering

**Objective:** Retrieve articles belonging to an author with 300,000 articles.

**Author:** Budi Santoso (Author ID ending in 001).

#### SQL Query

```sql
EXPLAIN (ANALYZE, BUFFERS)
SELECT
    ar.id,
    ar.title,
    ar.body,
    ar.created_at,
    a.id AS author_id,
    a.name AS author_name
FROM articles_kd7 ar
JOIN authors a ON a.id = ar.author_id
WHERE ar.author_id = 'a1000000-0000-4000-8000-000000000001'
ORDER BY ar.created_at DESC, ar.id DESC
LIMIT 10 OFFSET 0;
```

#### Actual Execution Plan

```text
Limit  (cost=0.70..4.46 rows=10 width=327) (actual time=1.920..4.653 rows=10.00 loops=1)
  Buffers: shared hit=6 read=10
  ->  Nested Loop  (cost=0.70..113736.64 rows=302566 width=327) (actual time=1.918..4.643 rows=10.00 loops=1)
        Buffers: shared hit=6 read=10
        ->  Index Scan using idx_articles_author_created_id on articles_kd7 ar  (cost=0.55..109946.39 rows=302566 width=300) (actual time=1.863..4.530 rows=10.00 loops=1)
              Index Cond: (author_id = 'a1000000-0000-4000-8000-000000000001'::text)
              Index Searches: 1
              Buffers: shared hit=4 read=10
        ->  Materialize  (cost=0.15..8.17 rows=1 width=64) (actual time=0.005..0.006 rows=1.00 loops=10)
              Storage: Memory  Maximum Storage: 17kB
              Buffers: shared hit=2
              ->  Index Scan using authors_pkey on authors a  (cost=0.15..8.17 rows=1 width=64) (actual time=0.034..0.036 rows=1.00 loops=1)
                    Index Cond: (id = 'a1000000-0000-4000-8000-000000000001'::text)
                    Index Searches: 1
                    Buffers: shared hit=2
Planning Time: 0.450 ms
Execution Time: 4.728 ms
```

#### Performance Metrics

| Metric | Result |
|---|---:|
| Planning Time | 0.450 ms |
| Execution Time | 4.728 ms |
| Shared Buffer Hits | 6 |
| Shared Buffer Reads | 10 |

#### Execution Plan Analysis

- PostgreSQL uses `idx_articles_author_created_id`.
- `Index Cond` filters records based on `author_id`.
- `Nested Loop` combines article records with author information.
- PostgreSQL reads 10 shared buffers from storage, while 6 shared buffers are cache hits.

**Benchmark Evidence:** `benchmark/02-large-author.png`

---

### 7.4 Scenario 3 — Long-tail Author Filtering

**Objective:** Retrieve articles belonging to an author with 50,000 articles.

**Author:** Fajar Nugraha (Author ID ending in 009).

#### SQL Query

```sql
EXPLAIN (ANALYZE, BUFFERS)
SELECT
    ar.id,
    ar.title,
    ar.body,
    ar.created_at,
    a.id AS author_id,
    a.name AS author_name
FROM articles_kd7 ar
JOIN authors a ON a.id = ar.author_id
WHERE ar.author_id = 'a1000000-0000-4000-8000-000000000009'
ORDER BY ar.created_at DESC, ar.id DESC
LIMIT 10 OFFSET 0;
```

#### Actual Execution Plan

```text
Limit  (cost=0.70..13.03 rows=10 width=327) (actual time=19.961..22.727 rows=10.00 loops=1)
  Buffers: shared hit=3 read=13
  ->  Nested Loop  (cost=0.70..61009.79 rows=49467 width=327) (actual time=19.960..22.718 rows=10.00 loops=1)
        Buffers: shared hit=3 read=13
        ->  Index Scan using idx_articles_author_created_id on articles_kd7 ar  (cost=0.55..60383.29 rows=49467 width=300) (actual time=19.890..22.593 rows=10.00 loops=1)
              Index Cond: (author_id = 'a1000000-0000-4000-8000-000000000009'::text)
              Index Searches: 1
              Buffers: shared hit=1 read=13
        ->  Materialize  (cost=0.15..8.17 rows=1 width=64) (actual time=0.007..0.007 rows=1.00 loops=10)
              Storage: Memory  Maximum Storage: 17kB
              Buffers: shared hit=2
              ->  Index Scan using authors_pkey on authors a  (cost=0.15..8.17 rows=1 width=64) (actual time=0.041..0.043 rows=1.00 loops=1)
                    Index Cond: (id = 'a1000000-0000-4000-8000-000000000009'::text)
                    Index Searches: 1
                    Buffers: shared hit=2
Planning Time: 0.315 ms
Execution Time: 22.792 ms
```

#### Performance Metrics

| Metric | Result |
|---|---:|
| Planning Time | 0.315 ms |
| Execution Time | 22.792 ms |
| Shared Buffer Hits | 3 |
| Shared Buffer Reads | 13 |

#### Execution Plan Analysis

- PostgreSQL uses `idx_articles_author_created_id`.
- `Index Cond` filters records based on `author_id`.
- `Nested Loop` combines article records with author information.
- The execution plan reports 16 shared buffer accesses: 3 cache hits and 13 reads.

**Benchmark Evidence:** `benchmark/03-long-tail-author.png`

---

### 7.5 Scenario 4 — Keyword Search

**Objective:** Search for the keyword `digital transformation` across article titles and content.

#### SQL Query

```sql
EXPLAIN (ANALYZE, BUFFERS)
SELECT
    ar.id,
    ar.title,
    ar.body,
    ar.created_at,
    a.id AS author_id,
    a.name AS author_name
FROM articles_kd7 ar
JOIN authors a ON a.id = ar.author_id
WHERE
    ar.title ILIKE '%digital transformation%'
    OR ar.body ILIKE '%digital transformation%'
ORDER BY ar.created_at DESC, ar.id DESC
LIMIT 10 OFFSET 0;
```

#### Actual Execution Plan

```text
Limit  (cost=0.58..5.44 rows=10 width=327) (actual time=0.091..0.362 rows=10.00 loops=1)
  Buffers: shared hit=37
  ->  Nested Loop  (cost=0.58..240476.74 rows=494999 width=327) (actual time=0.090..0.358 rows=10.00 loops=1)
        Buffers: shared hit=37
        ->  Index Scan using idx_articles_created_id on articles_kd7 ar  (cost=0.42..228108.33 rows=494999 width=300) (actual time=0.053..0.237 rows=10.00 loops=1)
              Filter: ((title ~~* '%digital transformation%'::text) OR (body ~~* '%digital transformation%'::text))
              Rows Removed by Filter: 8
              Index Searches: 1
              Buffers: shared hit=21
        ->  Memoize  (cost=0.16..0.18 rows=1 width=64) (actual time=0.010..0.010 rows=1.00 loops=10)
              Cache Key: ar.author_id
              Cache Mode: logical
              Hits: 2  Misses: 8  Evictions: 0  Overflows: 0  Memory Usage: 2kB
              Buffers: shared hit=16
              ->  Index Scan using authors_pkey on authors a  (cost=0.15..0.17 rows=1 width=64) (actual time=0.009..0.009 rows=1.00 loops=8)
                    Index Cond: (id = ar.author_id)
                    Index Searches: 8
                    Buffers: shared hit=16
Planning Time: 1.397 ms
Execution Time: 0.426 ms
```

#### Performance Metrics

| Metric | Result |
|---|---:|
| Planning Time | 1.397 ms |
| Execution Time | 0.426 ms |
| Shared Buffer Hits | 37 |

#### Execution Plan Analysis

- PostgreSQL uses `idx_articles_created_id` to retrieve articles in chronological order.
- Keyword matching is performed through the `Filter` operation using `ILIKE`.
- The keyword condition is not used as an `Index Cond`.
- Eight rows are removed by the filter before PostgreSQL finds 10 matching articles.
- The existing B-tree index does not directly accelerate substring searches using patterns such as `%keyword%`.

**Benchmark Evidence:** `benchmark/04-keyword-search.png`

---

## 8. Benchmark Analysis

The benchmark results demonstrate how PostgreSQL utilizes different indexes and execution strategies depending on the query scenario.

### Key Observations

**1. Unfiltered Article Listing**

The composite chronological index allows PostgreSQL to retrieve the latest articles without requiring an additional sorting operation.

**2. Large Author Filtering**

The composite author index supports efficient filtering and ordering. PostgreSQL can retrieve the requested records directly through an index scan.

**3. Long-tail Author Filtering**

The same composite index is selected. However, the observed execution time is higher than the large-author scenario.

The difference should not be interpreted as evidence that authors with fewer articles are inherently slower. Cache state, physical page placement, and storage activity can influence individual executions.

**4. Keyword Search**

The chronological index supports ordering, but substring matching is evaluated through a filter.

A dedicated trigram index could be evaluated as a potential optimization for substring searches.

## 9. Benchmark Evidence

Screenshots and supporting database evidence are stored in the following directory:

```text
docs/
└── benchmark/
    ├── 01-unfiltered-list.png
    ├── 02-large-author.png
    ├── 03-long-tail-author.png
    ├── 04-keyword-search.png
    ├── 05-data-distribution.png
    ├── 06-database-indexes.png
    └── 07-database-size.png
```

| Evidence | Description |
|---|---|
| 01-unfiltered-list.png | Unfiltered article listing execution plan |
| 02-large-author.png | Large author filtering execution plan |
| 03-long-tail-author.png | Long-tail author filtering execution plan |
| 04-keyword-search.png | Keyword search execution plan |
| 05-data-distribution.png | Benchmark dataset distribution |
| 06-database-indexes.png | Database index information |
| 07-database-size.png | Database size information |

## 10. Notes and Limitations

- Execution Time represents the result of a single benchmark execution, not an average across multiple runs.
- Execution times may vary depending on database cache conditions, storage performance, and system workload.
- All benchmark scenarios use `LIMIT 10` and `OFFSET 0`.
- Large-author and long-tail scenarios use `author_id` to distinguish authors with identical names.
- Keyword search uses substring matching through `ILIKE` and does not currently use a dedicated trigram index.
- Benchmark results should be interpreted within the context of the query structure, dataset size, and machine specifications.
- Query execution plans represent database-level performance measurements and should not be treated as complete API response-time measurements.

---

**Project:** Kumparan Backend Engineer Assessment  
**Database:** PostgreSQL 18  
**Benchmark Dataset:** 1,000,000 articles  
**Benchmark Scenarios:** 4  
**Status:** All four query execution plan scenarios successfully executed.