# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2024-06-14

### Added
- Initial release of `mssqluuid` package
- SQL Server UUID type with mixed-endian byte order support
- `New()` - Generate new UUIDs using google/uuid v4
- `Parse()` - Parse UUID strings in standard format
- `Scan()` - Database scanning for both binary and string formats
- `Value()` - Database value serialization with mixed-endian byte order
- `MarshalJSON()` / `UnmarshalJSON()` - JSON serialization support
- `String()` - Standard UUID string representation
- `IsNil()` - Check for nil/zero UUIDs
- `GormDataType()` - GORM v2 integration with `UNIQUEIDENTIFIER` type
- Complete test suite with 89.4% code coverage
- Benchmark tests for performance validation
- Examples for basic usage, database/sql, and GORM
- Comprehensive documentation and guides
- GitHub Actions CI workflow for automated testing

### Features
- ✅ Handles SQL Server's mixed-endian byte order (RFC 4122 variant)
- ✅ Compatible with `database/sql` package
- ✅ Full GORM v2 integration
- ✅ JSON serialization/deserialization
- ✅ Null-safe operations
- ✅ Zero dependencies (except google/uuid for generation)
- ✅ Well-tested and documented

[1.0.0]: https://github.com/kevinnapit/mssqluuid/releases/tag/v1.0.0
