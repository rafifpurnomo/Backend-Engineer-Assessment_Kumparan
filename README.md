# Kumparan Backend Engineer Assessment

A RESTful backend service for managing articles and authors, built with Go, Gin, and PostgreSQL.

## 1. Project Overview

This project implements a backend service for managing article and author data through REST API endpoints.

The application uses PostgreSQL as its primary database and native SQL queries through Go's database driver for database operations.

The project also includes database performance evaluation using a benchmark dataset containing **1,000,000 articles** to analyze query execution plans and indexing strategies.

## 2. Tech Stack

| Component | Technology |
|---|---|
| Programming Language | Go 1.26.4 |
| Web Framework | Gin |
| Database | PostgreSQL 18 |
| Database Access | Native SQL |
| API Testing | Postman |
| Database Benchmarking | EXPLAIN (ANALYZE, BUFFERS) |

## 3. Key Features

- Article management.
- Author management.
- RESTful API architecture.
- PostgreSQL database integration.
- SQL-based database operations.
- Article filtering by author.
- Article listing with sorting and pagination.
- Keyword search across article titles and content.
- Database indexing and query performance evaluation.

## 4. Project Structure

```text
articlesvc-kd7/
│
├── cmd/
│   └── api/
│       └── main.go
│
├── docs/
│   ├── README.md
│   └── benchmark/
│       ├── 01-unfiltered-list.png
│       ├── 02-large-author.png
│       ├── 03-long-tail-author.png
│       ├── 04-keyword-search.png
│       ├── 05-data-distribution.png
│       ├── 06-database-indexes.png
│       └── 07-database-size.png
│
├── src/
│   ├── config/
│   ├── controllers/
│   ├── handler/
│   ├── middleware/
│   ├── models/
│   ├── repo/
│   └── routes/
│
├── .env
├── .gitignore
├── go.mod
└── go.sum
```

## 5. Prerequisites

Untuk menjalankan aplikasi menggunakan Docker, siapkan:

- Docker Desktop atau Docker Engine yang sedang berjalan.
- Docker Compose v2 (`docker compose`).

Go 1.26.4 atau PostgreSQL 18 hanya diperlukan jika ingin menjalankan aplikasi tanpa Docker. Postman opsional untuk mencoba API.

## 6. Menjalankan dengan Docker

Dari direktori root project, salin file contoh environment:

```bash
cp .env.example .env
```

Di PowerShell, gunakan `Copy-Item .env.example .env`. Sesuaikan `DB_USER`, `DB_PASSWORD`, `DB_NAME`, atau `APP_PORT` di `.env` jika diperlukan. Nilai kredensial bawaan hanya untuk penggunaan lokal.

Bangun image dan jalankan aplikasi serta PostgreSQL:

```bash
docker compose up --build
```

Compose menunggu health check PostgreSQL sebelum menjalankan aplikasi. Di dalam jaringan Docker, aplikasi menggunakan hostname `db`; dari komputer host, API tersedia di `http://localhost:8080` (atau port yang diatur melalui `APP_PORT`). Endpoint pemeriksaan aplikasi adalah `GET http://localhost:8080/health`.

Schema dan data awal dimuat dari `scripts/01-schema.sql` lalu `scripts/02-seed.sql` saat PostgreSQL membuat data directory baru. Data awal berisi 3 author dan 5 artikel. Skrip init hanya berjalan sekali per data directory; mengubah skrip tidak mengubah database yang sudah ada.

Untuk melihat log aplikasi, buka terminal lain dan jalankan:

```bash
docker compose logs -f app
```

Tekan `Ctrl+C` untuk menghentikan proses `docker compose up`, atau jalankan:

```bash
docker compose down
```

Perintah tersebut menghentikan dan menghapus container, tetapi tetap menyimpan data PostgreSQL di named volume. Untuk menghapus container sekaligus seluruh data database:

```bash
docker compose down -v
```

Setelah volume dihapus, menjalankan kembali `docker compose up --build` akan membuat database baru dan menjalankan ulang skrip schema serta seed.

## 7. Environment Configuration

Untuk menjalankan aplikasi langsung di host (tanpa Docker), buat `.env` di root project dan gunakan `DB_HOST=localhost`. Saat berjalan melalui Compose, `DB_HOST` aplikasi diatur menjadi `db` secara otomatis.

```env
APP_PORT=8080

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=be_test_kumparan
DB_SSLMODE=disable
```

Adjust the database credentials according to your local PostgreSQL configuration.

**Note:** Do not commit your actual `.env` file or database credentials to the repository.

## 8. Installation

Clone the repository:

```bash
git clone <repository-url>
cd articlesvc-kd7
```

Download the Go dependencies:

```bash
go mod download
```

Verify the dependencies:

```bash
go mod tidy
```

Make sure PostgreSQL is running and the database has been configured.

## 9. Running the Application without Docker

Start the application using:

```bash
go run cmd/api/main.go
```

The server runs at:

```text
http://localhost:8080
```

For development with Air live reload, run:

```bash
air
```

## 10. Health Check

The application provides a health check endpoint:

```http
GET /health
```

Use this endpoint to verify that the API server is running.

## 11. Database Benchmark & Testing

Database performance evaluation was conducted using a dataset containing 1,000,000 articles.

The benchmark covers:

1. Unfiltered article listing.
2. Filtering by an author with a large number of articles.
3. Filtering by a long-tail author.
4. Keyword search across article content.

Detailed SQL queries, execution plans, benchmark analysis, and screenshots are available in:

**[Database Testing & Benchmark Documentation](docs/benchmark/README.md)**

## 12. AI Usage & Session References

AI tools were used as supporting tools during the development of this project, including for understanding requirements, discussing implementation approaches, debugging, code review, and documentation.

The following links provide references to AI-assisted development sessions, including the initial assessment discussion.

| Session | Link |
|---|---|
| BE Assesment Kumparan | [ChatGPT Session](https://chatgpt.com/g/g-p-6b0d27edb4c4819194b01cc19e309a50-be-assesment-kumparan/project) |

*Note: AI tools were used as development assistants. The implementation, testing, and final review of the project were conducted by the author.*

---

**Project:** Kumparan Backend Engineer Assessment  
**Language:** Go  
**Framework:** Gin  
**Database:** PostgreSQL
