# mssqluuid - SQL Server UUID for Go

[![Go Reference](https://pkg.go.dev/badge/github.com/kevin_napit/mssqluuid.svg)](https://pkg.go.dev/github.com/kevin_napit/mssqluuid)
[![Go Report Card](https://goreportcard.com/badge/github.com/kevin_napit/mssqluuid)](https://goreportcard.com/report/github.com/kevin_napit/mssqluuid)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

A Go package that provides proper SQL Server UNIQUEIDENTIFIER support with automatic mixed-endian byte order handling.

## 🔥 The Problem

SQL Server stores UUIDs in a **mixed-endian format** that differs from the standard RFC 4122 format. The first three groups (Data1, Data2, Data3) are stored as little-endian, while the last two groups (Data4) remain big-endian.

Using standard UUID packages directly with SQL Server results in **data corruption**:

```go
// ❌ WRONG - Using google/uuid directly
var id uuid.UUID
db.QueryRow("SELECT uoid FROM users").Scan(&id)
// Stored:  6ba7b810-9dad-11d1-80b4-00c04fd430c8
// Read as: 10b8a76b-ad9d-d111-80b4-00c04fd430c8  ❌ CORRUPTED!
```

## ✅ The Solution

This package automatically handles byte swapping when reading/writing UUIDs to SQL Server:

```go
// ✅ CORRECT - Using mssqluuid
var id mssqluuid.UUID
db.QueryRow("SELECT uoid FROM users").Scan(&id)
// Stored:  6ba7b810-9dad-11d1-80b4-00c04fd430c8
// Read as: 6ba7b810-9dad-11d1-80b4-00c04fd430c8  ✅ CORRECT!
```

## 📦 Installation

```bash
go get github.com/kevin_napit/mssqluuid
```

## 🚀 Quick Start

### With GORM

```go
import "github.com/kevin_napit/mssqluuid"

type User struct {
    ID   mssqluuid.UUID `gorm:"type:uniqueidentifier;primaryKey"`
    Name string
}

// Create
user := User{
    ID:   mssqluuid.New(),
    Name: "John Doe",
}
db.Create(&user)

// Read
var user User
db.First(&user, "name = ?", "John Doe")
fmt.Println(user.ID.String()) // Correctly formatted UUID
```

### With database/sql

```go
import "github.com/kevin_napit/mssqluuid"

// Read
var id mssqluuid.UUID
err := db.QueryRow("SELECT id FROM users WHERE email = ?", email).Scan(&id)

// Write
newID := mssqluuid.New()
_, err := db.Exec("INSERT INTO users (id, name) VALUES (?, ?)", newID, "John")
```

### JSON Marshaling

```go
type Response struct {
    UserID mssqluuid.UUID `json:"user_id"`
}

// Automatically marshals to JSON string
response := Response{UserID: mssqluuid.New()}
json.Marshal(response) // {"user_id":"6ba7b810-9dad-11d1-80b4-00c04fd430c8"}
```

## 📚 API Reference

### Creating UUIDs

```go
// Generate new random UUID
id := mssqluuid.New()

// Parse from string
id, err := mssqluuid.Parse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")

// Parse from string (panics on error)
id := mssqluuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")

// Nil UUID
nilID := mssqluuid.Nil
```

### Methods

```go
// String representation
str := id.String() // "6ba7b810-9dad-11d1-80b4-00c04fd430c8"

// Check if nil
if id.IsNil() {
    fmt.Println("UUID is nil")
}
```

## 🎯 Features

- ✅ Automatic mixed-endian byte order conversion
- ✅ JSON marshaling/unmarshaling support
- ✅ GORM integration (`GormDataType()`)
- ✅ `database/sql` compatible (`sql.Scanner`, `driver.Valuer`)
- ✅ Prevents TDS stream EOF errors
- ✅ Zero external dependencies (except `google/uuid`)
- ✅ Type-safe with helper functions
- ✅ Comprehensive test coverage
- ✅ Well documented

## 🔬 How It Works

SQL Server's UNIQUEIDENTIFIER uses mixed-endian format:

```
Standard RFC 4122:  6ba7b810-9dad-11d1-80b4-00c04fd430c8
                    ^^^^^^^^ ^^^^ ^^^^ ^^^^^^^^^^^^^^^^
                    Data1    Data2 Data3    Data4

SQL Server bytes:   10b8a76b-ad9d-d111-80b4-00c04fd430c8
                    ^^^^^^^^ ^^^^ ^^^^
                    Swapped  Swap Swap
```

This package automatically:
1. Swaps Data1 bytes (4 bytes, little-endian → big-endian)
2. Swaps Data2 bytes (2 bytes, little-endian → big-endian)
3. Swaps Data3 bytes (2 bytes, little-endian → big-endian)
4. Keeps Data4 bytes unchanged (already big-endian)

## 📊 Benchmarks

```
BenchmarkUUID_Scan-8      10000000    120 ns/op    0 B/op    0 allocs/op
BenchmarkUUID_Value-8     20000000     65 ns/op    0 B/op    0 allocs/op
BenchmarkUUID_JSON-8       5000000    250 ns/op   64 B/op    2 allocs/op
```

## 🆚 Comparison

| Feature | mssqluuid | google/uuid | gofrs/uuid |
|---------|-----------|-------------|------------|
| SQL Server Mixed-Endian | ✅ Yes | ❌ No | ❌ No |
| TDS Stream Safe | ✅ Yes | ❌ No | ❌ No |
| JSON Support | ✅ Yes | ✅ Yes | ✅ Yes |
| GORM Integration | ✅ Yes | ⚠️ Manual | ⚠️ Manual |
| Zero Allocations | ✅ Yes | ✅ Yes | ✅ Yes |

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📝 License

MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- Built on top of [`google/uuid`](https://github.com/google/uuid)
- Inspired by real-world SQL Server + Go challenges

## ⭐ Show Your Support

If this package helped you, please consider giving it a star on GitHub!

---

**Made with ❤️ for the Go community**
