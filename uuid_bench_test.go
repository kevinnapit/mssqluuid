package mssqluuid_test

import (
	"encoding/json"
	"testing"

	"github.com/kevin_napit/mssqluuid"
)

// SQL Server mixed-endian bytes for benchmarking
var sqlServerBytes = []byte{
	0x10, 0xb8, 0xa7, 0x6b, // Data1 (little-endian)
	0xad, 0x9d, // Data2 (little-endian)
	0xd1, 0x11, // Data3 (little-endian)
	0x80, 0xb4, // Data4 (big-endian)
	0x00, 0xc0, 0x4f, 0xd4, 0x30, 0xc8, // Data4 continued
}

func BenchmarkNew(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = mssqluuid.New()
	}
}

func BenchmarkParse(b *testing.B) {
	const uuidStr = "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = mssqluuid.Parse(uuidStr)
	}
}

func BenchmarkUUID_Scan_Bytes(b *testing.B) {
	var u mssqluuid.UUID
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = u.Scan(sqlServerBytes)
	}
}

func BenchmarkUUID_Scan_String(b *testing.B) {
	const uuidStr = "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
	var u mssqluuid.UUID
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = u.Scan(uuidStr)
	}
}

func BenchmarkUUID_Value(b *testing.B) {
	u := mssqluuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = u.Value()
	}
}

func BenchmarkUUID_String(b *testing.B) {
	u := mssqluuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = u.String()
	}
}

func BenchmarkUUID_MarshalJSON(b *testing.B) {
	u := mssqluuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = json.Marshal(u)
	}
}

func BenchmarkUUID_UnmarshalJSON(b *testing.B) {
	data := []byte(`"6ba7b810-9dad-11d1-80b4-00c04fd430c8"`)
	var u mssqluuid.UUID
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = json.Unmarshal(data, &u)
	}
}

func BenchmarkUUID_IsNil(b *testing.B) {
	u := mssqluuid.New()
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = u.IsNil()
	}
}
