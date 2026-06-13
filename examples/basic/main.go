package main

import (
	"fmt"

	"github.com/kevin_napit/mssqluuid"
)

func main() {
	// Generate new UUID
	id := mssqluuid.New()
	fmt.Println("Generated UUID:", id.String())

	// Parse UUID from string
	parsed, err := mssqluuid.Parse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")
	if err != nil {
		panic(err)
	}
	fmt.Println("Parsed UUID:", parsed.String())

	// Check if UUID is nil
	nilUUID := mssqluuid.Nil
	fmt.Println("Is nil UUID:", nilUUID.IsNil())
	fmt.Println("Is generated UUID nil:", id.IsNil())

	// Simulate SQL Server byte format (mixed-endian)
	// This represents how SQL Server stores: 6ba7b810-9dad-11d1-80b4-00c04fd430c8
	sqlServerBytes := []byte{
		0x10, 0xb8, 0xa7, 0x6b, // Data1 (little-endian)
		0xad, 0x9d, // Data2 (little-endian)
		0xd1, 0x11, // Data3 (little-endian)
		0x80, 0xb4, // Data4 (big-endian)
		0x00, 0xc0, 0x4f, 0xd4, 0x30, 0xc8, // Data4 continued
	}

	var scannedUUID mssqluuid.UUID
	err = scannedUUID.Scan(sqlServerBytes)
	if err != nil {
		panic(err)
	}
	fmt.Println("Scanned from SQL Server bytes:", scannedUUID.String())
}
