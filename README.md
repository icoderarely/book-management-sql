# Book Management API

A RESTful API for managing a collection of books, built with Go using gorilla/mux for routing and GORM as the ORM, backed by MySQL.

## Project Structure

```
.
├── cmd/
│   └── main/
│       └── main.go              # Application entry point
├── pkg/
│   ├── config/
│   │   └── app.go               # Database connection configuration
│   ├── controllers/
│   │   └── book-controller.go   # HTTP handler functions (CRUD)
│   ├── models/
│   │   └── book.go              # Book data model and DB operations
│   ├── routes/
│   │   └── bookstore-routes.go  # Route registration
│   └── utils/
│       └── utils.go             # Utility helpers (JSON body parser)
├── go.mod
└── go.sum
```

## Prerequisites

- **Go 1.25.0+**
- **MySQL** server running and accessible

## Configuration

The application reads database configuration from environment variables with the following defaults:

| Variable      | Default        |
|---------------|----------------|
| `DB_USER`     | `icoderarely`  |
| `DB_PASSWORD` | `password`     |
| `DB_HOST`     | `127.0.0.1`   |
| `DB_PORT`     | `3306`         |
| `DB_NAME`     | `simplerest`   |

Ensure the target database exists before starting the application. The `books` table will be auto-migrated by GORM on startup.

## Getting Started

### Run directly

```bash
go run cmd/main/main.go
```

### Build and run

```bash
go build -o bookstore ./cmd/main/
./bookstore
```

The server starts on **port 8080**.

## API Endpoints

| Method   | Path              | Description             |
|----------|-------------------|-------------------------|
| `POST`   | `/books`          | Create a new book       |
| `GET`    | `/books`          | List all books          |
| `GET`    | `/books/{bookID}` | Get a book by ID        |
| `PUT`    | `/books/{bookID}` | Update a book           |
| `DELETE` | `/books/{bookID}` | Delete a book           |

### Book Model

```json
{
  "ID": 1,
  "CreatedAt": "2026-01-01T00:00:00Z",
  "UpdatedAt": "2026-01-01T00:00:00Z",
  "DeletedAt": null,
  "name": "Book Title",
  "author": "Author Name",
  "publication": "Publisher Name"
}
```

### Example Requests

**Create a book:**

```bash
curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -d '{"name":"The Go Programming Language","author":"Donovan & Kernighan","publication":"Addison-Wesley"}'
```

**List all books:**

```bash
curl http://localhost:8080/books
```

**Get a specific book:**

```bash
curl http://localhost:8080/books/1
```

**Update a book:**

```bash
curl -X PUT http://localhost:8080/books/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Updated Title"}'
```

**Delete a book:**

```bash
curl -X DELETE http://localhost:8080/books/1
```

## Dependencies

- [gorilla/mux](https://github.com/gorilla/mux) - HTTP request multiplexer
- [GORM](https://gorm.io/) - ORM library for Go
- [gorm.io/driver/mysql](https://github.com/go-gorm/mysql) - MySQL driver for GORM
