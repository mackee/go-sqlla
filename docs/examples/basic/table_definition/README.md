# Table Definition Example

This example demonstrates how to define a table using Go struct annotations and generate type-safe SQL query builders with [go-sqlla](https://github.com/mackee/go-sqlla) and [go-genddl](https://github.com/mackee/go-genddl).

## Overview

- Shows how to define a `User` table as a Go struct.
- Demonstrates code generation for both SQL schema and query builders.
- Includes tests for inserting and selecting data using the generated code.
- Highlights type safety and compile-time checks.

## Note

[go-sqlla](https://github.com/mackee/go-sqlla) and [go-genddl](https://github.com/mackee/go-genddl) are complementary tools by the same author and are often used together, but you are not required to use both in every project.  
You can use go-sqlla for type-safe query builder code generation, and optionally use go-genddl for schema generation as needed.

## Files

- `main.go`  
  Table definition using struct tags and comments for go-sqlla/go-genddl.
- `main_test.go`  
  Example tests: setup, insert, select, and type-safety demonstration.
- `schema.sql`  
  Auto-generated SQL schema (via go-genddl).
- `users.gen.go`  
  Auto-generated query builder (via go-sqlla).

## How to Use

1. **Generate code and schema:**
   ```sh
   go generate
   ```
   This will generate `schema.sql` and `users.gen.go`.

2. **Run tests:**
   ```sh
   go test
   ```

## Key Points

- **Type Safety:** All queries are type-safe; compile-time errors occur for type mismatches.
- **No Reflection:** All code is generated, so no runtime reflection is used.
- **Easy Testing:** The test demonstrates setup, insert, and select using SQLite.

## Requirements

- Go 1.22.0 or later
- [go-sqlla](https://github.com/mackee/go-sqlla)
- [go-genddl](https://github.com/mackee/go-genddl)
- [github.com/mattn/go-sqlite3](https://github.com/mattn/go-sqlite3) (for testing)
