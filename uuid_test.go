package mssqluuid_test

import (
	"encoding/json"
	"testing"

	mssqluuid "github.com/kevin_napit/mssqluuid"
)

func TestNew(t *testing.T) {
	u := mssqluuid.New()
	if u.IsNil() {
		t.Error("New() should not return nil UUID")
	}
}

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "valid UUID",
			input:   "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
			wantErr: false,
		},
		{
			name:    "invalid UUID",
			input:   "invalid-uuid",
			wantErr: true,
		},
		{
			name:    "empty string",
			input:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := mssqluuid.Parse(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Parse() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestUUID_Scan_MixedEndian(t *testing.T) {
	// SQL Server mixed-endian bytes for UUID: 6ba7b810-9dad-11d1-80b4-00c04fd430c8
	sqlServerBytes := []byte{
		0x10, 0xb8, 0xa7, 0x6b, // Data1 (little-endian)
		0xad, 0x9d, // Data2 (little-endian)
		0xd1, 0x11, // Data3 (little-endian)
		0x80, 0xb4, // Data4 (big-endian)
		0x00, 0xc0, 0x4f, 0xd4, 0x30, 0xc8, // Data4 continued
	}

	expected := "6ba7b810-9dad-11d1-80b4-00c04fd430c8"

	var u mssqluuid.UUID
	err := u.Scan(sqlServerBytes)
	if err != nil {
		t.Fatalf("Scan() failed: %v", err)
	}

	if u.String() != expected {
		t.Errorf("Expected %s, got %s", expected, u.String())
	}
}

func TestUUID_Scan_String(t *testing.T) {
	input := "6ba7b810-9dad-11d1-80b4-00c04fd430c8"

	var u mssqluuid.UUID
	err := u.Scan(input)
	if err != nil {
		t.Fatalf("Scan() failed: %v", err)
	}

	if u.String() != input {
		t.Errorf("Expected %s, got %s", input, u.String())
	}
}

func TestUUID_Scan_Nil(t *testing.T) {
	var u mssqluuid.UUID
	err := u.Scan(nil)
	if err != nil {
		t.Fatalf("Scan(nil) failed: %v", err)
	}

	if !u.IsNil() {
		t.Error("Expected nil UUID after Scan(nil)")
	}
}

func TestUUID_Scan_InvalidType(t *testing.T) {
	var u mssqluuid.UUID
	err := u.Scan(12345) // int type
	if err == nil {
		t.Error("Scan() should fail for unsupported types")
	}
}

func TestUUID_Scan_InvalidByteLength(t *testing.T) {
	var u mssqluuid.UUID
	err := u.Scan([]byte{1, 2, 3}) // wrong length
	if err == nil {
		t.Error("Scan() should fail for invalid byte length")
	}
}

func TestUUID_Value(t *testing.T) {
	u := mssqluuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")

	val, err := u.Value()
	if err != nil {
		t.Fatalf("Value() failed: %v", err)
	}

	str, ok := val.(string)
	if !ok {
		t.Error("Value() should return string type")
	}

	if str != "6ba7b810-9dad-11d1-80b4-00c04fd430c8" {
		t.Errorf("Expected %s, got %s", "6ba7b810-9dad-11d1-80b4-00c04fd430c8", str)
	}
}

func TestUUID_Value_Nil(t *testing.T) {
	u := mssqluuid.Nil

	val, err := u.Value()
	if err != nil {
		t.Fatalf("Value() failed: %v", err)
	}

	if val != nil {
		t.Errorf("Expected nil, got %v", val)
	}
}

func TestUUID_JSON(t *testing.T) {
	original := mssqluuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")

	// Marshal
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("MarshalJSON() failed: %v", err)
	}

	expected := `"6ba7b810-9dad-11d1-80b4-00c04fd430c8"`
	if string(data) != expected {
		t.Errorf("Expected %s, got %s", expected, string(data))
	}

	// Unmarshal
	var unmarshaled mssqluuid.UUID
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Fatalf("UnmarshalJSON() failed: %v", err)
	}

	if unmarshaled.String() != original.String() {
		t.Errorf("Expected %s, got %s", original, unmarshaled)
	}
}

func TestUUID_JSON_Nil(t *testing.T) {
	var u mssqluuid.UUID
	err := json.Unmarshal([]byte(`""`), &u)
	if err != nil {
		t.Fatalf("UnmarshalJSON() failed: %v", err)
	}

	if !u.IsNil() {
		t.Error("Expected nil UUID after unmarshaling empty string")
	}
}

func TestUUID_String(t *testing.T) {
	expected := "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
	u := mssqluuid.MustParse(expected)

	if u.String() != expected {
		t.Errorf("Expected %s, got %s", expected, u.String())
	}
}

func TestUUID_IsNil(t *testing.T) {
	if !mssqluuid.Nil.IsNil() {
		t.Error("Nil UUID should return true for IsNil()")
	}

	u := mssqluuid.New()
	if u.IsNil() {
		t.Error("New UUID should return false for IsNil()")
	}
}

func TestUUID_GormDataType(t *testing.T) {
	u := mssqluuid.UUID{}
	if u.GormDataType() != "uniqueidentifier" {
		t.Errorf("Expected 'uniqueidentifier', got '%s'", u.GormDataType())
	}
}
