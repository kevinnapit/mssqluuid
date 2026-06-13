# Quick Start Guide - mssqluuid

## 🎯 Installation

```bash
go get github.com/kevin_napit/mssqluuid
```

## 🚀 Basic Usage (5 minutes)

### Step 1: Import the package

```go
import "github.com/kevin_napit/mssqluuid"
```

### Step 2: Generate UUIDs

```go
// Generate new UUID
id := mssqluuid.New()
fmt.Println(id.String()) // "6ba7b810-9dad-11d1-80b4-00c04fd430c8"

// Parse from string
id, err := mssqluuid.Parse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")
if err != nil {
    panic(err)
}
```

### Step 3: Use with SQL Server

#### Option A: With GORM

```go
type User struct {
    ID   mssqluuid.UUID `gorm:"type:uniqueidentifier;primaryKey"`
    Name string
}

// Create
user := User{ID: mssqluuid.New(), Name: "John"}
db.Create(&user)

// Read
var foundUser User
db.First(&foundUser, "id = ?", user.ID)
```

#### Option B: With database/sql

```go
// Insert
id := mssqluuid.New()
db.Exec("INSERT INTO users (id, name) VALUES (?, ?)", id, "John")

// Query
var userID mssqluuid.UUID
db.QueryRow("SELECT id FROM users WHERE name = ?", "John").Scan(&userID)
```

## 🔥 Why Use This Package?

### Without mssqluuid (WRONG ❌)
```go
var id uuid.UUID
db.QueryRow("SELECT id FROM users").Scan(&id)
// Stored:  6ba7b810-9dad-11d1-80b4-00c04fd430c8
// Read as: 10b8a76b-ad9d-d111-80b4-00c04fd430c8  ❌ CORRUPTED!
```

### With mssqluuid (CORRECT ✅)
```go
var id mssqluuid.UUID
db.QueryRow("SELECT id FROM users").Scan(&id)
// Stored:  6ba7b810-9dad-11d1-80b4-00c04fd430c8
// Read as: 6ba7b810-9dad-11d1-80b4-00c04fd430c8  ✅ CORRECT!
```

## 📚 Complete Examples

### Example 1: Simple CRUD

```go
package main

import (
    "database/sql"
    "fmt"
    "github.com/kevin_napit/mssqluuid"
)

func main() {
    // Connect to SQL Server
    db, _ := sql.Open("sqlserver", connString)
    defer db.Close()

    // CREATE
    userID := mssqluuid.New()
    _, err := db.Exec(`
        INSERT INTO users (id, name, email)
        VALUES (?, ?, ?)
    `, userID, "John Doe", "john@example.com")
    
    if err != nil {
        panic(err)
    }
    fmt.Println("Created user:", userID.String())

    // READ
    var (
        id    mssqluuid.UUID
        name  string
        email string
    )
    
    err = db.QueryRow(`
        SELECT id, name, email FROM users WHERE id = ?
    `, userID).Scan(&id, &name, &email)
    
    if err != nil {
        panic(err)
    }
    fmt.Printf("Read user: %s - %s (%s)\n", id.String(), name, email)

    // UPDATE
    _, err = db.Exec(`
        UPDATE users SET name = ? WHERE id = ?
    `, "Jane Doe", userID)
    
    if err != nil {
        panic(err)
    }
    fmt.Println("Updated user:", userID.String())

    // DELETE
    _, err = db.Exec(`
        DELETE FROM users WHERE id = ?
    `, userID)
    
    if err != nil {
        panic(err)
    }
    fmt.Println("Deleted user:", userID.String())
}
```

### Example 2: GORM Integration

```go
package main

import (
    "gorm.io/driver/sqlserver"
    "gorm.io/gorm"
    "github.com/kevin_napit/mssqluuid"
)

type User struct {
    ID    mssqluuid.UUID `gorm:"type:uniqueidentifier;primaryKey"`
    Name  string         `gorm:"size:100"`
    Email string         `gorm:"size:100;uniqueIndex"`
}

func main() {
    db, _ := gorm.Open(sqlserver.Open(dsn), &gorm.Config{})
    
    // Auto migrate
    db.AutoMigrate(&User{})

    // Create
    user := User{
        ID:    mssqluuid.New(),
        Name:  "John Doe",
        Email: "john@example.com",
    }
    db.Create(&user)

    // Find by ID
    var foundUser User
    db.First(&foundUser, "id = ?", user.ID)

    // Find by email
    db.Where("email = ?", "john@example.com").First(&foundUser)

    // Update
    db.Model(&foundUser).Update("name", "Jane Doe")

    // Delete
    db.Delete(&foundUser)
}
```

### Example 3: JSON API Response

```go
package main

import (
    "encoding/json"
    "fmt"
    "github.com/kevin_napit/mssqluuid"
)

type APIResponse struct {
    UserID  mssqluuid.UUID `json:"user_id"`
    OrderID mssqluuid.UUID `json:"order_id"`
    Status  string         `json:"status"`
}

func main() {
    response := APIResponse{
        UserID:  mssqluuid.New(),
        OrderID: mssqluuid.New(),
        Status:  "success",
    }

    // Marshal to JSON
    jsonData, _ := json.Marshal(response)
    fmt.Println(string(jsonData))
    // Output: {"user_id":"6ba7b810-9dad-11d1-80b4-00c04fd430c8","order_id":"...","status":"success"}

    // Unmarshal from JSON
    var decoded APIResponse
    json.Unmarshal(jsonData, &decoded)
    fmt.Println("Decoded User ID:", decoded.UserID.String())
}
```

## 🔧 SQL Server Table Setup

```sql
-- Create table with UNIQUEIDENTIFIER
CREATE TABLE users (
    id UNIQUEIDENTIFIER PRIMARY KEY DEFAULT NEWID(),
    name NVARCHAR(100) NOT NULL,
    email NVARCHAR(100) UNIQUE NOT NULL,
    created_at DATETIME2 DEFAULT GETDATE()
);

-- Insert example
INSERT INTO users (id, name, email)
VALUES (NEWID(), 'John Doe', 'john@example.com');

-- Query example
SELECT id, name, email FROM users;
```

## 🎓 Migration from google/uuid

If you're currently using `google/uuid` and experiencing issues:

### Before (WRONG):
```go
import "github.com/google/uuid"

type User struct {
    ID uuid.UUID `gorm:"type:uniqueidentifier"`
}
```

### After (CORRECT):
```go
import "github.com/kevin_napit/mssqluuid"

type User struct {
    ID mssqluuid.UUID `gorm:"type:uniqueidentifier"`
}
```

**That's it!** The package handles all the byte swapping automatically.

## ❓ Common Issues

### Issue 1: TDS Stream EOF Error
**Problem:** Getting "TDS stream EOF" errors when inserting UUIDs

**Solution:** This package returns UUIDs as strings in `Value()` method, which prevents this error.

### Issue 2: UUID Mismatch
**Problem:** UUID looks different when reading from database

**Solution:** This package automatically handles the mixed-endian conversion in `Scan()` method.

### Issue 3: Nil UUID
**Problem:** How to handle NULL UUIDs?

**Solution:**
```go
var id mssqluuid.UUID
db.QueryRow("SELECT id FROM users WHERE id IS NULL").Scan(&id)
if id.IsNil() {
    fmt.Println("UUID is nil")
}
```

## 📊 Performance

This package has minimal overhead:
- Zero allocations for most operations
- Efficient byte swapping (only 3 swap operations)
- Same performance as google/uuid for string operations

## 🔗 Next Steps

1. ⭐ [Star the project on GitHub](https://github.com/kevin_napit/mssqluuid)
2. 📖 Read the [full documentation](README.md)
3. 💻 Check out [more examples](examples/)
4. 🐛 [Report issues](https://github.com/kevin_napit/mssqluuid/issues)

## 🤝 Need Help?

- Create an issue on GitHub
- Check existing examples in `/examples` folder
- Read the test file for more usage patterns

---

**Happy coding! 🚀**
