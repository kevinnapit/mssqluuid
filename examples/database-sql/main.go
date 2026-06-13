package main

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/kevin_napit/mssqluuid"
	// _ "github.com/denisenkom/go-mssqldb" // Uncomment when using real DB
)

func main() {
	// Example connection string (commented out - requires actual SQL Server)
	/*
		connString := "sqlserver://username:password@localhost:1433?database=testdb"
		db, err := sql.Open("sqlserver", connString)
		if err != nil {
			log.Fatal("Error connecting to database:", err)
		}
		defer db.Close()

		err = db.Ping()
		if err != nil {
			log.Fatal("Error pinging database:", err)
		}

		fmt.Println("Successfully connected to SQL Server")
	*/

	// Example: Insert with UUID
	insertExample()

	// Example: Query with UUID
	queryExample()

	// Example: Update with UUID
	updateExample()
}

func insertExample() {
	fmt.Println("\n=== INSERT Example ===")

	// Generate new UUID
	userID := mssqluuid.New()
	fmt.Println("Generated User ID:", userID.String())

	// Pseudo-code for insert (requires actual DB connection)
	/*
		query := `
			INSERT INTO users (id, name, email, created_at)
			VALUES (?, ?, ?, GETDATE())
		`

		_, err := db.Exec(query, userID, "John Doe", "john@example.com")
		if err != nil {
			log.Fatal("Error inserting user:", err)
		}

		fmt.Println("User inserted successfully with ID:", userID.String())
	*/
}

func queryExample() {
	fmt.Println("\n=== QUERY Example ===")

	// Pseudo-code for query (requires actual DB connection)
	/*
		query := `
			SELECT id, name, email
			FROM users
			WHERE email = ?
		`

		var (
			id    mssqluuid.UUID
			name  string
			email string
		)

		err := db.QueryRow(query, "john@example.com").Scan(&id, &name, &email)
		if err != nil {
			if err == sql.ErrNoRows {
				fmt.Println("No user found")
				return
			}
			log.Fatal("Error querying user:", err)
		}

		fmt.Printf("Found user: ID=%s, Name=%s, Email=%s\n", id.String(), name, email)
	*/

	// Example: Query multiple rows
	/*
		query := `SELECT id, name FROM users WHERE created_at > ?`

		rows, err := db.Query(query, time.Now().AddDate(0, -1, 0))
		if err != nil {
			log.Fatal("Error querying users:", err)
		}
		defer rows.Close()

		for rows.Next() {
			var (
				id   mssqluuid.UUID
				name string
			)

			if err := rows.Scan(&id, &name); err != nil {
				log.Fatal("Error scanning row:", err)
			}

			fmt.Printf("User: ID=%s, Name=%s\n", id.String(), name)
		}
	*/
}

func updateExample() {
	fmt.Println("\n=== UPDATE Example ===")

	// Parse existing UUID
	existingID := mssqluuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")
	fmt.Println("Updating user with ID:", existingID.String())

	// Pseudo-code for update (requires actual DB connection)
	/*
		query := `
			UPDATE users
			SET name = ?, updated_at = GETDATE()
			WHERE id = ?
		`

		result, err := db.Exec(query, "Jane Doe", existingID)
		if err != nil {
			log.Fatal("Error updating user:", err)
		}

		rowsAffected, _ := result.RowsAffected()
		fmt.Printf("Updated %d row(s)\n", rowsAffected)
	*/
}

// Example: Transaction with UUID
func transactionExample(db *sql.DB) {
	fmt.Println("\n=== TRANSACTION Example ===")

	tx, err := db.Begin()
	if err != nil {
		log.Fatal("Error starting transaction:", err)
	}
	defer tx.Rollback()

	// Insert user
	userID := mssqluuid.New()
	_, err = tx.Exec(`
		INSERT INTO users (id, name, email)
		VALUES (?, ?, ?)
	`, userID, "Alice", "alice@example.com")
	if err != nil {
		log.Fatal("Error inserting user:", err)
	}

	// Insert related order
	orderID := mssqluuid.New()
	_, err = tx.Exec(`
		INSERT INTO orders (id, user_id, total)
		VALUES (?, ?, ?)
	`, orderID, userID, 99.99)
	if err != nil {
		log.Fatal("Error inserting order:", err)
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		log.Fatal("Error committing transaction:", err)
	}

	fmt.Printf("Transaction completed: User=%s, Order=%s\n", userID.String(), orderID.String())
}
