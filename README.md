# go-sqlla

[![Go Reference](https://pkg.go.dev/badge/github.com/mackee/go-sqlla/v2.svg)](https://pkg.go.dev/github.com/mackee/go-sqlla/v2)
[![Go Report Card](https://goreportcard.com/badge/github.com/mackee/go-sqlla/v2)](https://goreportcard.com/report/github.com/mackee/go-sqlla/v2)
[![License](https://img.shields.io/github/license/mackee/go-sqlla)](https://github.com/mackee/go-sqlla/blob/master/LICENSE)

## Introduction

go-sqlla is a type-safe, reflection-free SQL builder for Go, powered by code generation.
It enables you to define your database schema as Go structs and automatically generates fluent, type-safe SQL builder code.
By eliminating reflection and leveraging compile-time checks, go-sqlla provides high performance, IDE-friendly code completion, and robust SQL injection prevention.
This project is designed for developers who want to write safe, maintainable, and efficient database code in Go, supporting MySQL, SQLite, and PostgreSQL out of the box.


## Table of Contents

- [go-sqlla](#go-sqlla)
  - [Introduction](#introduction)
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
  - [Performance Considerations](#performance-considerations)
  - [Contributing](#contributing)
  - [License](#license)

## Features

- **Type Safety**: Compile-time type checking for all queries and operations, reducing runtime errors.
- **Reflection-Free**: No runtime reflection; all code is generated for maximum performance.
- **Code Generation**: Generates SQL builder code directly from your Go struct definitions.
- **SQL Injection Prevention**: Uses prepared statements everywhere for robust security.
- **Multiple Database Support**: Out-of-the-box support for MySQL, SQLite, and PostgreSQL.
- **Plugin System**: Easily extend functionality with a flexible plugin system (count, timeHooks, slice, relations, and more).
- **Lightweight & Fast**: Minimal dependencies, small footprint, and optimized for speed.
- **IDE Friendly**: Full code completion and static analysis support.
- **Easy Integration**: Works seamlessly with standard Go tools and workflows.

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

1. Define your table structure in Go:

```go
package table

//go:generate sqlla

//sqlla:table people
type Person struct {
    ID        uint64 `db:"id"`
    FirstName string `db:"first_name"`
    LastName  string `db:"last_name"`
}
```

2. Prepare the corresponding DDL as `schema.sql`:

```sql
CREATE TABLE people (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL
);
```

3. Create the SQLite database (`people.db`) using the DDL:

```bash
sqlite3 people.db < schema.sql
```

4. Generate the SQL builder code:

```bash
go generate
```

5. Use the generated code:

```go
package main

import (
    "database/sql"
    "log"

    "your/package/table"
    _ "github.com/mattn/go-sqlite3"
)

func main() {
    db, err := sql.Open("sqlite3", "./people.db")
    if err != nil {
        log.Fatalf("failed connect database: %s", err)
    }

    // ORM-style: Fetch a single person by ID using SingleContext
    ctx := context.Background()
    person, err := table.NewPersonSQL().Select().ID(1).SingleContext(
        ctx, db,
    )
    if err != nil {
        log.Fatalf("query exec error: %s", err)
    }

    log.Printf("id=%d, first_name=%s, last_name=%s",
        person.ID, person.FirstName, person.LastName)
}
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

## Performance Considerations

go-sqlla is designed for performance:

- **No Reflection**: Uses generated code instead of reflection
- **Prepared Statements**: Uses prepared statements for better performance and security
- **Minimal Allocations**: Minimizes memory allocations
- **Compile-Time Checks**: Catches errors at compile time rather than runtime

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
