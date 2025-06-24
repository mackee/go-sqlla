# go-sqlla

[![Go Reference](https://pkg.go.dev/badge/github.com/mackee/go-sqlla/v2.svg)](https://pkg.go.dev/github.com/mackee/go-sqlla/v2)
[![Go Report Card](https://goreportcard.com/badge/github.com/mackee/go-sqlla/v2)](https://goreportcard.com/report/github.com/mackee/go-sqlla/v2)
[![License](https://img.shields.io/github/license/mackee/go-sqlla)](https://github.com/mackee/go-sqlla/blob/master/LICENSE)

## Introduction

go-sqlla is a type-safe SQL builder for Go that embraces a specific philosophy: provide a DSL that feels natural in Go syntax while keeping the generated SQL predictable and easy to understand.

**Our Opinion:**
- SQL should be constructed using Go's type system and syntax 
- The resulting SQL should be easily imaginable from the Go code
- Code generation should reduce boilerplate while maintaining transparency
- The tool should serve as "better SQL within Go" rather than hiding SQL complexity

go-sqlla generates fluent, type-safe SQL builder code from your Go struct definitions, supporting MySQL, SQLite, and PostgreSQL. It's designed for developers who want to leverage Go's compile-time safety while maintaining a clear understanding of the SQL being executed.

## Why go-sqlla?

Different ORMs and SQL builders have different philosophies. Here's when go-sqlla might be a good fit for your project:

**Choose go-sqlla if you:**
- Want SQL that's easily predictable from your Go code
- Prefer compile-time safety over runtime flexibility
- Like code generation for reducing boilerplate
- Want to stay close to SQL while gaining type safety
- Need IDE support with autocompletion and refactoring

**Consider alternatives if you:**
- Prefer runtime query building flexibility
- Want full ORM features like eager loading and relationships
- Need complex query capabilities beyond basic CRUD
- Want to abstract away SQL entirely

go-sqlla aims to be a reliable tool in the Go ecosystem alongside other excellent libraries, each serving different needs and preferences.


## Table of Contents

- [go-sqlla](#go-sqlla)
  - [Introduction](#introduction)
  - [Why go-sqlla?](#why-go-sqlla)
  - [Table of Contents](#table-of-contents)
  - [Features](#features)
  - [Installation](#installation)
    - [For Go 1.23 and earlier](#for-go-123-and-earlier)
    - [For Go 1.24 and later](#for-go-124-and-later)
  - [Quick Start](#quick-start)
  - [Basic Usage](#basic-usage)
    - [Table Definition](#table-definition)
    - [SELECT Operations](#select-operations)
    - [INSERT Operations](#insert-operations)
    - [UPDATE Operations](#update-operations)
    - [DELETE Operations](#delete-operations)
  - [Advanced Usage](#advanced-usage)
    - [Complex Conditions](#complex-conditions)
    - [ORDER BY, LIMIT, OFFSET](#order-by-limit-offset)
    - [JOIN Operations](#join-operations)
    - [GROUP BY Operations](#group-by-operations)
  - [Plugin System](#plugin-system)
    - [Count Plugin](#count-plugin)
    - [TimeHooks Plugin](#timehooks-plugin)
    - [Slice Plugin](#slice-plugin)
    - [Relations Plugin](#relations-plugin)
  - [Database Support](#database-support)
    - [MySQL](#mysql)
    - [SQLite](#sqlite)
    - [PostgreSQL](#postgresql)
  - [Design Principles](#design-principles)
  - [Contributing](#contributing)
  - [License](#license)

## Features

- **Type Safety**: Compile-time type checking for all queries and operations
- **Code Generation**: Generates SQL builder code from Go struct definitions, eliminating runtime reflection
- **Predictable SQL**: DSL designed to make the resulting SQL easily understandable
- **Prepared Statements**: Uses prepared statements throughout for security
- **Multi-Database**: Support for MySQL, SQLite, and PostgreSQL
- **Plugin System**: Extensible with plugins for common patterns (count, timeHooks, slice, relations)
- **Go Integration**: Works with standard Go tooling and development workflows
- **IDE Support**: Full code completion, refactoring, and static analysis

## Installation

### For Go 1.23 and earlier

To ensure the sqlla command version matches the version used in your project's go.mod, use the following steps:

```bash
go get github.com/mackee/go-sqlla/v2/cmd/sqlla@latest
go run github.com/mackee/go-sqlla/v2/cmd/sqlla
```

### For Go 1.24 and later

With Go 1.24 and later, you can manage CLI tools under go modules:

```bash
go get -tool github.com/mackee/go-sqlla/v2/cmd/sqlla
go tool sqlla
```

> **Note:** Always use the same version of the sqlla command as specified in your go.mod. If the versions differ, the generated code and dependencies may not match.

## Quick Start

> **Coming in v3:** The `sqlla init` command will make getting started even easier.

**Current approach:**

1. Install sqlla:
```bash
go get github.com/mackee/go-sqlla/v2/cmd/sqlla@latest
```

2. Define your table structure:
```go
package record

//go:generate go run github.com/mackee/go-sqlla/v2/cmd/sqlla

//sqlla:table users
type User struct {
    ID    int64  `db:"id,primarykey,autoincrement"`
    Name  string `db:"name"`
    Email string `db:"email"`
}
```

3. Generate the SQL builder:
```bash
go generate ./record
```

4. Use type-safe SQL operations:
```go
// Create user
user, err := record.NewUserSQL().Insert().
    ValueName("John Doe").
    ValueEmail("john@example.com").
    ExecContext(ctx, db)

// Find user by email
user, err := record.NewUserSQL().Select().
    Email("john@example.com").
    SingleContext(ctx, db)

// Update user
_, err = record.NewUserSQL().Update().
    SetName("Jane Doe").
    WhereID(user.ID).
    ExecContext(ctx, db)
```

**Coming soon in v3:**
```bash
sqlla init record    # Creates complete setup
go generate ./record # Generate SQL builders
# Ready to use!
```

## Basic Usage

### Table Definition

Define your table structure using Go structs with the `//sqlla:table` comment to specify the table name:

```go
//sqlla:table users
type User struct {
    ID        int64     `db:"id"`
    Name      string    `db:"name"`
    Email     string    `db:"email"`
    CreatedAt time.Time `db:"created_at"`
    UpdatedAt time.Time `db:"updated_at"`
}
```

> **Note:** The `//+table:` annotation is still available but will be deprecated in the future. Please use `//sqlla:table` going forward.

The `db` tag is used to specify the column name in the database.

### SELECT Operations

The generated code provides ORM-style methods for fetching records:

```go
// Fetch a single user by ID
user, err := NewUserSQL().Select().ID(1).SingleContext(
    context.Background(), db,
)
if err != nil {
    log.Fatalf("query exec error: %s", err)
}

// Fetch all users with a specific name
users, err := NewUserSQL().Select().Name("John").AllContext(
    context.Background(), db,
)
if err != nil {
    log.Fatalf("query exec error: %s", err)
}

// Fetch users with multiple conditions
users, err = NewUserSQL().Select().Name("John").Email("%example.com", sqlla.OpLike).AllContext(
    context.Background(), db,
)
if err != nil {
    log.Fatalf("query exec error: %s", err)
}
```

### INSERT Operations

Insert operations are similarly straightforward:

```go
// Insert a new user
user := User{
    Name:      "John Doe",
    Email:     "john@example.com",
    CreatedAt: time.Now(),
    UpdatedAt: time.Now(),
}
q := NewUserSQL().Insert().Values(user)
query, args, err := q.ToSql()
// Generates: INSERT INTO users (name, email, created_at, updated_at) VALUES (?, ?, ?, ?)

// Execute the query
result, err := db.Exec(query, args...)
```

### UPDATE Operations

Update operations allow you to modify existing records:

```go
// Update a user's email
q := NewUserSQL().Update().SetEmail("new@example.com").WhereID(1)
query, args, err := q.ToSql()
// Generates: UPDATE users SET email = ? WHERE id = ?

// Update multiple fields
q := NewUserSQL().Update().
    SetName("Jane Doe").
    SetEmail("jane@example.com").
    SetUpdatedAt(time.Now()).
    WhereID(1)
query, args, err := q.ToSql()
// Generates: UPDATE users SET name = ?, email = ?, updated_at = ? WHERE id = ?
```

### DELETE Operations

Delete operations remove records from the database:

```go
// Delete a user by ID
q := NewUserSQL().Delete().WhereID(1)
query, args, err := q.ToSql()
// Generates: DELETE FROM users WHERE id = ?

// Delete with complex conditions
q := NewUserSQL().Delete().WhereEmailLike("%example.com").AndNameEQ("John")
query, args, err := q.ToSql()
// Generates: DELETE FROM users WHERE email LIKE ? AND name = ?
```

## Advanced Usage

### Complex Conditions

go-sqlla supports complex conditions with AND/OR operators:

```go
// AND conditions
q := NewUserSQL().Select().
    NameEQ("John").
    AndEmailLike("%example.com")

// OR conditions
q := NewUserSQL().Select().
    NameEQ("John").
    OrNameEQ("Jane")

// Combining AND and OR
q := NewUserSQL().Select().
    NameEQ("John").
    AndEmailLike("%example.com").
    OrNameEQ("Jane")
```

### ORDER BY, LIMIT, OFFSET

You can add ORDER BY, LIMIT, and OFFSET clauses to your queries:

```go
// ORDER BY
q := NewUserSQL().Select().OrderByID(sqlla.DESC)
// Generates: SELECT ... FROM users ORDER BY id DESC

// LIMIT and OFFSET
q := NewUserSQL().Select().Limit(10).Offset(20)
// Generates: SELECT ... FROM users LIMIT 10 OFFSET 20

// Combining clauses
q := NewUserSQL().Select().
    NameLike("%John%").
    OrderByCreatedAt(sqlla.DESC).
    Limit(10)
// Generates: SELECT ... FROM users WHERE name LIKE ? ORDER BY created_at DESC LIMIT 10
```

### JOIN Operations

go-sqlla supports JOIN operations:

```go
// Define the tables
//+table: users
type User struct {
    ID   int64  `db:"id"`
    Name string `db:"name"`
}

//+table: posts
type Post struct {
    ID     int64  `db:"id"`
    UserID int64  `db:"user_id"`
    Title  string `db:"title"`
}

// Join users and posts
userSQL := NewUserSQL()
postSQL := NewPostSQL()

q := userSQL.Select().
    Join(postSQL.TableName(), "users.id = posts.user_id").
    NameEQ("John")
// Generates: SELECT users.id, users.name FROM users JOIN posts ON users.id = posts.user_id WHERE users.name = ?
```

### GROUP BY Operations

GROUP BY operations are also supported:

```go
// GROUP BY with COUNT
q := NewUserSQL().Select("COUNT(*) as count").
    GroupBy("name")
// Generates: SELECT COUNT(*) as count FROM users GROUP BY name
```

## Plugin System

go-sqlla provides a plugin system to extend its functionality. Plugins are enabled using the `//sqlla:plugin` comment.

### Count Plugin

The Count plugin adds methods to count records:

```go
//sqlla:plugin count
//+table: users
type User struct {
    ID   int64  `db:"id"`
    Name string `db:"name"`
}

// Usage
q := NewUserSQL().Count().NameLike("%John%")
query, args, err := q.ToSql()
// Generates: SELECT COUNT(*) FROM users WHERE name LIKE ?
```

### TimeHooks Plugin

The TimeHooks plugin automatically sets created_at and updated_at fields:

```go
//sqlla:plugin timeHooks
//+table: users
type User struct {
    ID        int64     `db:"id"`
    Name      string    `db:"name"`
    CreatedAt time.Time `db:"created_at"`
    UpdatedAt time.Time `db:"updated_at"`
}

// The CreatedAt and UpdatedAt fields will be automatically set on insert
// The UpdatedAt field will be automatically updated on update
```

### Slice Plugin

The Slice plugin adds methods to work with slices:

```go
//sqlla:plugin slice
//+table: users
type User struct {
    ID   int64  `db:"id"`
    Name string `db:"name"`
}

// Usage
ids := []int64{1, 2, 3}
q := NewUserSQL().Select().IDIn(ids)
// Generates: SELECT id, name FROM users WHERE id IN (?, ?, ?)
```

### Relations Plugin

The Relations plugin adds methods to work with related tables:

```go
//sqlla:plugin relations
//+table: users
type User struct {
    ID   int64  `db:"id"`
    Name string `db:"name"`
}

//sqlla:plugin relations
//+table: posts
type Post struct {
    ID     int64  `db:"id"`
    UserID int64  `db:"user_id" rel:"users.id"`
    Title  string `db:"title"`
}

// Usage
userSQL := NewUserSQL()
postSQL := NewPostSQL()

// Get posts for a user
q := postSQL.Select().UserIDEQ(1)
// Generates: SELECT id, user_id, title FROM posts WHERE user_id = ?

// Get user for a post
post := Post{ID: 1, UserID: 2, Title: "Hello"}
q := userSQL.Select().IDEQByPost(post)
// Generates: SELECT id, name FROM users WHERE id = ?
```

## Database Support

go-sqlla supports multiple databases with different dialects.

### MySQL

MySQL is the default dialect. No special configuration is needed:

```go
//go:generate sqlla
```

MySQL-specific features:

```go
// ON DUPLICATE KEY UPDATE
user := User{Name: "John", Email: "john@example.com"}
q := NewUserSQL().Insert().Values(user).OnDuplicateKeyUpdate().SetName("John Updated")
// Generates: INSERT INTO users (...) VALUES (...) ON DUPLICATE KEY UPDATE name = ?
```

### SQLite

SQLite uses the same dialect as MySQL:

```go
//go:generate sqlla
```

### PostgreSQL

> **Note:** PostgreSQL support is currently available only in the RC (Release Candidate) version.
> To use PostgreSQL features, you must explicitly specify the RC version:
>
> ```bash
> go get github.com/mackee/go-sqlla/v2@v2.99.0-rc2
> go get -tool github.com/mackee/go-sqlla/v2/cmd/sqlla@v2.99.0-rc2
> ```

For PostgreSQL, specify the dialect:

```go
//go:generate sqlla --dialect=postgresql
```

PostgreSQL-specific features:

```go
// ON CONFLICT DO UPDATE
user := User{Name: "John", Email: "john@example.com"}
q := NewUserSQL().Insert().Values(user).OnConflictDoUpdate("id").SetName("John Updated")
// Generates: INSERT INTO users (...) VALUES (...) ON CONFLICT (id) DO UPDATE SET name = ?

// Returning clause
q := NewUserSQL().Insert().Values(user).Returning("id")
// Generates: INSERT INTO users (...) VALUES (...) RETURNING id
```

## Design Principles

go-sqlla follows these design principles:

- **No Runtime Reflection**: Uses generated code for type safety and predictable behavior
- **Prepared Statements**: Consistently uses prepared statements for security and efficiency
- **Compile-Time Validation**: Catches errors during compilation rather than at runtime
- **Minimal Runtime Overhead**: Generated code aims to be straightforward and efficient

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
