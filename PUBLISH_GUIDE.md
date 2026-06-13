# 🚀 Publishing Guide - mssqluuid

## ✅ Pre-Publishing Checklist

- [x] All tests passing (`go test -v`)
- [x] Test coverage > 85% (currently 89.4%)
- [x] Documentation complete (README.md, QUICKSTART.md)
- [x] Examples created (basic, gorm, database-sql)
- [x] License file added (MIT)
- [x] .gitignore configured
- [x] CI/CD workflow configured (.github/workflows/test.yml)

## 📦 Step 1: Initial Git Commit

```bash
# Add all files
git add .

# Create initial commit
git commit -m "Initial commit: SQL Server UUID package with mixed-endian support

- Add UUID type with automatic byte order conversion
- Add comprehensive tests (89.4% coverage)
- Add examples for GORM and database/sql
- Add CI/CD workflow
- Add documentation"

# Check commit
git log --oneline
```

## 🌐 Step 2: Create GitHub Repository

### Option A: Using GitHub Web Interface

1. Go to https://github.com/new
2. Repository name: `mssqluuid`
3. Description: `SQL Server UUID for Go with automatic mixed-endian byte order handling`
4. Public repository
5. **DO NOT** initialize with README (we already have one)
6. **DO NOT** add .gitignore (we already have one)
7. **DO NOT** add license (we already have one)
8. Click "Create repository"

### Option B: Using GitHub CLI

```bash
# Install GitHub CLI if needed: https://cli.github.com/

# Login to GitHub
gh auth login

# Create repository
gh repo create mssqluuid --public --description "SQL Server UUID for Go with automatic mixed-endian byte order handling" --source=. --remote=origin --push
```

## 🔗 Step 3: Connect Local Repository to GitHub

```bash
# Add remote (replace kevin_napit with your GitHub username)
git remote add origin https://github.com/kevin_napit/mssqluuid.git

# Rename branch to main (optional, if you prefer main over master)
git branch -M main

# Push to GitHub
git push -u origin main
```

## 🏷️ Step 4: Create First Release

### Using GitHub Web Interface:

1. Go to your repository: https://github.com/kevin_napit/mssqluuid
2. Click on "Releases" → "Create a new release"
3. Click "Choose a tag" → Type `v1.0.0` → Click "Create new tag: v1.0.0 on publish"
4. Release title: `v1.0.0 - Initial Release`
5. Description:

```markdown
## 🎉 Initial Release

SQL Server UUID package with automatic mixed-endian byte order handling for Go.

### ✨ Features

- ✅ Automatic byte swapping for SQL Server's mixed-endian UNIQUEIDENTIFIER format
- ✅ GORM integration with `GormDataType()` method
- ✅ JSON marshaling/unmarshaling support
- ✅ Compatible with `database/sql` (`sql.Scanner`, `driver.Valuer`)
- ✅ Prevents TDS stream EOF errors
- ✅ Zero external dependencies (except google/uuid)
- ✅ Comprehensive test coverage (89.4%)
- ✅ Type-safe helper functions
- ✅ Well documented with examples

### 📦 Installation

\`\`\`bash
go get github.com/kevin_napit/mssqluuid@v1.0.0
\`\`\`

### 🚀 Quick Start

\`\`\`go
import "github.com/kevin_napit/mssqluuid"

// Generate new UUID
id := mssqluuid.New()

// Use with GORM
type User struct {
    ID mssqluuid.UUID \`gorm:"type:uniqueidentifier;primaryKey"\`
    Name string
}

// Use with database/sql
var id mssqluuid.UUID
db.QueryRow("SELECT id FROM users WHERE email = ?", email).Scan(&id)
\`\`\`

### 📚 Documentation

- [README](README.md) - Complete documentation
- [Quick Start Guide](QUICKSTART.md) - Get started in 5 minutes
- [Examples](examples/) - Working examples for GORM, database/sql

### 🐛 Bug Reports

Please report issues at: https://github.com/kevin_napit/mssqluuid/issues

### 🙏 Acknowledgments

Built on top of [google/uuid](https://github.com/google/uuid)
```

6. Check "Set as the latest release"
7. Click "Publish release"

### Using GitHub CLI:

```bash
gh release create v1.0.0 --title "v1.0.0 - Initial Release" --notes "Initial release of SQL Server UUID package with mixed-endian support"
```

## 📊 Step 5: Verify pkg.go.dev Listing

1. Wait 5-10 minutes after creating the release
2. Visit: https://pkg.go.dev/github.com/kevin_napit/mssqluuid
3. If it doesn't appear, click "Request" button to manually trigger indexing
4. The documentation will be automatically generated from your code comments

## 🎯 Step 6: Add Repository Topics (GitHub)

Go to your repository settings and add these topics:
- `go`
- `golang`
- `sql-server`
- `uuid`
- `database`
- `gorm`
- `mssql`
- `uniqueidentifier`
- `sqlserver`
- `mixed-endian`

## 📈 Step 7: Add Badges to README

Your README already has these badges:
- Go Reference (pkg.go.dev)
- Go Report Card
- License

To enable Go Report Card:
1. Visit: https://goreportcard.com/
2. Submit your repository URL
3. Wait for the report to generate

## 🔒 Step 8: Enable Security Features

### Enable Dependabot:
1. Go to Settings → Security → Code security and analysis
2. Enable "Dependabot alerts"
3. Enable "Dependabot security updates"

### Enable CodeQL:
Your repository already has `.github/workflows/test.yml` which includes staticcheck.
CodeQL can be added separately if needed.

## 📣 Step 9: Promote Your Package

### Reddit
Post to r/golang:
```
Title: [Library] mssqluuid - Fix SQL Server UUID corruption in Go

Body:
I created a package to solve a common problem when using UUIDs with SQL Server in Go.

**The Problem:**
SQL Server stores UUIDs in mixed-endian format, causing corruption when using standard UUID libraries.

**The Solution:**
This package automatically handles byte order conversion.

GitHub: https://github.com/kevin_napit/mssqluuid
pkg.go.dev: https://pkg.go.dev/github.com/kevin_napit/mssqluuid

Features:
- GORM integration
- JSON support
- Prevents TDS stream errors
- 89% test coverage

Would love to hear your feedback!
```

### Twitter/X
```
🚀 Just released mssqluuid - a Go package that fixes UUID corruption with SQL Server!

✅ Auto byte-swapping
✅ GORM integration  
✅ JSON support
✅ 89% test coverage

github.com/kevin_napit/mssqluuid

#golang #sqlserver #opensource
```

### Dev.to / Medium
Write a blog post explaining:
1. The problem (SQL Server mixed-endian format)
2. Your solution
3. How to use the package
4. Code examples

### Stack Overflow
Answer existing questions about SQL Server UUID issues in Go and mention your package.

## 📝 Step 10: Maintenance Checklist

### Regular Tasks:
- [ ] Respond to issues within 48 hours
- [ ] Review and merge pull requests
- [ ] Update dependencies monthly
- [ ] Monitor Go Report Card score
- [ ] Check for security vulnerabilities

### Version Updates:
- Patch version (v1.0.x): Bug fixes
- Minor version (v1.x.0): New features (backward compatible)
- Major version (vx.0.0): Breaking changes

## 🎯 Success Metrics

Track these metrics:
- GitHub stars
- pkg.go.dev page views
- Issues opened/closed
- Pull requests
- Forks
- Downloads (via Go module proxy stats)

## 📞 Support Channels

Create these files:
- `.github/ISSUE_TEMPLATE/bug_report.md`
- `.github/ISSUE_TEMPLATE/feature_request.md`
- `.github/PULL_REQUEST_TEMPLATE.md`
- `CONTRIBUTING.md`
- `CODE_OF_CONDUCT.md`

## 🎉 Congratulations!

Your package is now published and ready to help the Go community!

### Quick Links:
- Repository: https://github.com/kevin_napit/mssqluuid
- Documentation: https://pkg.go.dev/github.com/kevin_napit/mssqluuid
- Go Report: https://goreportcard.com/report/github.com/kevin_napit/mssqluuid

---

**Need help?** Create an issue or reach out to the Go community on Reddit, Discord, or Slack.
