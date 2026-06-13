package main

import (
	"fmt"

	"github.com/kevin_napit/mssqluuid"
)

// User model with SQL Server UUID
type User struct {
	ID    mssqluuid.UUID `gorm:"type:uniqueidentifier;primaryKey"`
	Name  string         `gorm:"type:varchar(100)"`
	Email string         `gorm:"type:varchar(100);uniqueIndex"`
}

// Product model with SQL Server UUID
type Product struct {
	ID         mssqluuid.UUID `gorm:"type:uniqueidentifier;primaryKey"`
	Name       string         `gorm:"type:varchar(100)"`
	Price      float64
	CategoryID mssqluuid.UUID `gorm:"type:uniqueidentifier"`
}

func main() {
	// Example: Create new user
	user := User{
		ID:    mssqluuid.New(),
		Name:  "John Doe",
		Email: "john@example.com",
	}

	fmt.Println("User ID:", user.ID.String())
	fmt.Println("User Name:", user.Name)

	// Example: Create new product with category reference
	product := Product{
		ID:         mssqluuid.New(),
		Name:       "Laptop",
		Price:      999.99,
		CategoryID: mssqluuid.New(),
	}

	fmt.Println("\nProduct ID:", product.ID.String())
	fmt.Println("Product Name:", product.Name)
	fmt.Println("Category ID:", product.CategoryID.String())

	// Example GORM usage (pseudo-code - requires actual DB connection)
	/*
		db, err := gorm.Open(sqlserver.Open(dsn), &gorm.Config{})
		if err != nil {
			panic(err)
		}

		// Auto migrate
		db.AutoMigrate(&User{}, &Product{})

		// Create
		db.Create(&user)

		// Find by ID
		var foundUser User
		db.First(&foundUser, "id = ?", user.ID)
		fmt.Println("Found user:", foundUser.Name)

		// Find by email
		db.Where("email = ?", "john@example.com").First(&foundUser)

		// Update
		db.Model(&foundUser).Update("name", "Jane Doe")

		// Delete
		db.Delete(&foundUser)
	*/
}
