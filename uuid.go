// Package mssqluuid provides a SQL Server compatible UUID type that handles
// the mixed-endian format used by SQL Server's UNIQUEIDENTIFIER type.
//
// SQL Server stores UUIDs in a mixed-endian format where the first three groups
// (Data1, Data2, Data3) are little-endian and the last two groups (Data4) are
// big-endian. This differs from the standard RFC 4122 format, causing data
// corruption when using standard UUID libraries directly with SQL Server.
//
// This package automatically handles the byte order conversion when reading from
// and writing to SQL Server databases.
//
// Example usage with GORM:
//
//	type User struct {
//	    ID mssqluuid.UUID `gorm:"type:uniqueidentifier;primaryKey"`
//	    Name string
//	}
//
// Example usage with database/sql:
//
//	var id mssqluuid.UUID
//	err := db.QueryRow("SELECT id FROM users WHERE email = ?", email).Scan(&id)
package mssqluuid

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

// UUID is a SQL Server compatible UUID type that handles mixed-endian format.
type UUID struct {
	uuid.UUID
}

// New generates a new random UUID.
func New() UUID {
	return UUID{UUID: uuid.New()}
}

// Parse parses a UUID string into a UUID type.
func Parse(s string) (UUID, error) {
	parsed, err := uuid.Parse(s)
	if err != nil {
		return UUID{}, fmt.Errorf("failed to parse UUID: %w", err)
	}
	return UUID{UUID: parsed}, nil
}

// MustParse is like Parse but panics on error.
func MustParse(s string) UUID {
	u, err := Parse(s)
	if err != nil {
		panic(err)
	}
	return u
}

// Nil represents a nil UUID (all zeros).
var Nil = UUID{UUID: uuid.Nil}

// Scan implements sql.Scanner interface.
// Converts SQL Server's mixed-endian uniqueidentifier to standard UUID.
func (u *UUID) Scan(value any) error {
	if value == nil {
		u.UUID = uuid.Nil
		return nil
	}

	switch v := value.(type) {
	case []byte:
		if len(v) != 16 {
			return fmt.Errorf("invalid byte length %d, expected 16", len(v))
		}

		// SQL Server stores UUID in mixed-endian format:
		// - Data1 (4 bytes): little-endian
		// - Data2 (2 bytes): little-endian
		// - Data3 (2 bytes): little-endian
		// - Data4 (8 bytes): big-endian (already correct)
		//
		// Convert to standard RFC 4122 format by swapping bytes.
		v[0], v[1], v[2], v[3] = v[3], v[2], v[1], v[0] // Swap Data1
		v[4], v[5] = v[5], v[4]                         // Swap Data2
		v[6], v[7] = v[7], v[6]                         // Swap Data3

		parsed, err := uuid.FromBytes(v)
		if err != nil {
			return fmt.Errorf("failed to parse UUID from bytes: %w", err)
		}
		u.UUID = parsed
		return nil

	case string:
		parsed, err := uuid.Parse(v)
		if err != nil {
			return fmt.Errorf("failed to parse UUID from string: %w", err)
		}
		u.UUID = parsed
		return nil

	default:
		return fmt.Errorf("unsupported type %T for UUID", value)
	}
}

// Value implements driver.Valuer interface.
// Returns UUID as string to avoid TDS stream EOF errors with SQL Server driver.
func (u UUID) Value() (driver.Value, error) {
	if u.UUID == uuid.Nil {
		return nil, nil
	}
	// Return as string instead of []byte to ensure compatibility with
	// SQL Server driver and avoid TDS stream EOF errors on strict servers.
	return u.String(), nil
}

// String returns the string representation of the UUID.
func (u UUID) String() string {
	return u.UUID.String()
}

// IsNil returns true if the UUID is nil (all zeros).
func (u UUID) IsNil() bool {
	return u.UUID == uuid.Nil
}

// MarshalJSON implements json.Marshaler interface.
func (u UUID) MarshalJSON() ([]byte, error) {
	return json.Marshal(u.UUID.String())
}

// UnmarshalJSON implements json.Unmarshaler interface.
func (u *UUID) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	if s == "" || s == "null" {
		u.UUID = uuid.Nil
		return nil
	}

	parsed, err := uuid.Parse(s)
	if err != nil {
		return fmt.Errorf("failed to unmarshal UUID: %w", err)
	}
	u.UUID = parsed
	return nil
}

// GormDataType returns the data type for GORM.
func (UUID) GormDataType() string {
	return "uniqueidentifier"
}
