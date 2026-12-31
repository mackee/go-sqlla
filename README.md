# sqlla

[![Go Reference](https://pkg.go.dev/badge/github.com/mackee/go-sqlla/v3.svg)](https://pkg.go.dev/github.com/mackee/go-sqlla/v3)
[![Go Report Card](https://goreportcard.com/badge/github.com/mackee/go-sqlla/v3)](https://goreportcard.com/report/github.com/mackee/go-sqlla/v3)
[![License](https://img.shields.io/github/license/mackee/go-sqlla)](https://github.com/mackee/go-sqlla/blob/master/LICENSE)

## Introduction

sqlla is a type-safe SQL builder for Go that embraces a specific philosophy: provide a DSL that feels natural in Go syntax while keeping the generated SQL predictable and easy to understand.

**Our Opinion:**
- SQL should be constructed using Go's type system and syntax 
- The resulting SQL should be easily imaginable from the Go code
- Code generation should reduce boilerplate while maintaining transparency
- The tool should serve as "better SQL within Go" rather than hiding SQL complexity

sqlla generates fluent, type-safe SQL builder code from your Go struct definitions, supporting MySQL, SQLite, and PostgreSQL. It's designed for developers who want to leverage Go's compile-time safety while maintaining a clear understanding of the SQL being executed.

## Why sqlla?

Different ORMs and SQL builders have different philosophies. Here's when sqlla might be a good fit for your project:

**Choose sqlla if you:**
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

sqlla aims to be a reliable tool in the Go ecosystem alongside other excellent libraries, each serving different needs and preferences.


## Table of Contents

- [sqlla](#sqlla)
  - [Introduction](#introduction)
  - [Why sqlla?](#why-sqlla)
  - [Table of Contents](#table-of-contents)
  - [Features](#features)
  - [Requirements](#requirements)
  - [Installation](#installation)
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
    - [Table Plugin](#table-plugin)
  - [Database Support](#database-support)
    - [MySQL](#mysql)
    - [SQLite](#sqlite)
    - [PostgreSQL](#postgresql)
  - [Migrating from v2](#migrating-from-v2)
  - [Design Principles](#design-principles)
  - [Contributing](#contributing)
  - [License](#license)

## Features

- **Type Safety**: Compile-time type checking for all queries and operations
- **Code Generation**: Generates SQL builder code from Go struct definitions, eliminating runtime reflection
- **Predictable SQL**: DSL designed to make the resulting SQL easily understandable
- **Prepared Statements**: Uses prepared statements throughout for security
- **Multi-Database**: Support for MySQL, SQLite, and PostgreSQL
- **Plugin System**: Extensible with plugins for common patterns (count, timeHooks, slice, relations, table)
- **Go Integration**: Works with standard Go tooling and development workflows
- **IDE Support**: Full code completion, refactoring, and static analysis

## Requirements

sqlla requires **Go 1.26 or later**.

## Installation

sqlla is managed as a tool dependency of your module, so that the command version always matches the library version in your go.mod:

```bash
go get -tool github.com/mackee/go-sqlla/v3/cmd/sqlla
go tool sqlla
```

> **Note:** Always use the same version of the sqlla command as specified in your go.mod. If the versions differ, the generated code and dependencies may not match.

## Quick Start

1. Register sqlla as a tool of your module:
```bash
go get -tool github.com/mackee/go-sqlla/v3/cmd/sqlla
```

2. Scaffold a package with `sqlla init`:
```bash
go tool sqlla init record
```

This creates `record/generate.go` with the `go:generate` directive and `record/user.go` with a sample table. Use `--package` and `--dialect` to change the package name and the SQL dialect:

```bash
go tool sqlla init record --package=domain --dialect=postgresql
```

3. Define your table structure (`record/user.go`):
```go
package record

//sqlla:table users
type User struct {
    ID    int64  `db:"id,primarykey,autoincrement"`
    Name  string `db:"name"`
    Email string `db:"email"`
}
```

4. Generate the SQL builder:
```bash
go generate ./record
```

5. Use type-safe SQL operations:
```go
// Create user
user, err := record.NewUserSQL().Insert().
    ValueName("John Doe").
    ValueEmail("john@example.com").
    ExecContext(ctx, db)

// Find user by email
user, err = record.NewUserSQL().Select().
    Email("john@example.com").
    SingleContext(ctx, db)

// Update user
_, err = record.NewUserSQL().Update().
    SetName("Jane Doe").
    WhereID(user.ID).
    ExecContext(ctx, db)
```

## Basic Usage

### Table Definition

Define your table structure using Go structs with the `//sqlla:table` comment to specify the table name:

```go
//sqlla:table users
type User struct {
    ID        int64     `db:"id,primarykey,autoincrement"`
    Name      string    `db:"name"`
    Email     string    `db:"email"`
    CreatedAt time.Time `db:"created_at"`
    UpdatedAt time.Time `db:"updated_at"`
}
```

The `db` tag specifies the column name in the database. Mark the primary key with `primarykey`.

> **Note:** The `//+table:` annotation is still available but will be deprecated in the future. Please use `//sqlla:table` going forward.

The examples below use this table with the default (MySQL) dialect. `...` in the generated SQL stands for the column list.

### SELECT Operations

Each column has a method that adds a condition. The conditions are joined with AND, and compare with `=` unless an operator is given:

```go
// Fetch a single user by ID
user, err := NewUserSQL().Select().ID(1).SingleContext(ctx, db)

// Fetch all users with a specific name
users, err := NewUserSQL().Select().Name("John").AllContext(ctx, db)

// Fetch users with multiple conditions
users, err = NewUserSQL().Select().
    Name("John").
    Email("%example.com", sqlla.OpLike).
    AllContext(ctx, db)
```

`ToSql` returns the query and its arguments without running it:

```go
query, args, err := NewUserSQL().Select().Name("John").ToSql()
// Generates: SELECT ... FROM `users` WHERE `name` = ?;
```

### INSERT Operations

```go
q := NewUserSQL().Insert().
    ValueName("John Doe").
    ValueEmail("john@example.com").
    ValueCreatedAt(now).
    ValueUpdatedAt(now)
// Generates: INSERT INTO `users` (`created_at`,`email`,`name`,`updated_at`) VALUES (?,?,?,?);

// Execute the query and fetch the inserted row
user, err := q.ExecContext(ctx, db)

// Execute the query only
result, err := q.ExecContextWithoutSelect(ctx, db)
```

Insert several rows at once with `BulkInsert`:

```go
bi := NewUserSQL().BulkInsert()
bi.Append(
    NewUserSQL().Insert().ValueName("John"),
    NewUserSQL().Insert().ValueName("Jane"),
)
// Generates: INSERT INTO `users` (`name`) VALUES (?),(?);
_, err := bi.ExecContext(ctx, db)
```

### UPDATE Operations

```go
q := NewUserSQL().Update().
    SetName("Jane Doe").
    SetEmail("jane@example.com").
    WhereID(1)
// Generates: UPDATE `users` SET `email` = ?, `name` = ? WHERE `id` = ?;
_, err := q.ExecContext(ctx, db)
```

### DELETE Operations

```go
q := NewUserSQL().Delete().
    Email("%example.com", sqlla.OpLike).
    Name("John")
// Generates: DELETE FROM `users` WHERE `email` LIKE ? AND `name` = ?;
_, err := q.ExecContext(ctx, db)
```

## Advanced Usage

### Complex Conditions

```go
// Operators
q := NewUserSQL().Select().ID(10, sqlla.OpGreaterEqual)
// Generates: SELECT ... FROM `users` WHERE `id` >= ?;

// IN
q := NewUserSQL().Select().IDIn(1, 2, 3)
// Generates: SELECT ... FROM `users` WHERE `id` IN(?,?,?);

// AND and OR
q := NewUserSQL().Select().
    Email("%example.com", sqlla.OpLike).
    Or(
        NewUserSQL().Select().Name("John"),
        NewUserSQL().Select().Name("Jane"),
    )
// Generates: SELECT ... FROM `users` WHERE `email` LIKE ? AND (( `name` = ? ) OR ( `name` = ? ));
```

#### IN requires at least one value

Methods such as `IDIn` must receive at least one value. The compiler cannot check the length of a slice, so check it before you pass one:

```go
if len(ids) == 0 {
    return nil, nil
}
q := NewUserSQL().Select().IDIn(ids...)
```

If there are no values, `IDIn` itself does not report it. `ToSql` and the methods that run the query return an error that wraps `sqlla.ErrEmptyIn`, and no query is sent to the database.

### ORDER BY, LIMIT, OFFSET

Each `OrderBy` call adds a column. Earlier calls take precedence:

```go
// ORDER BY
q := NewUserSQL().Select().OrderByID(sqlla.Desc)
// Generates: SELECT ... FROM `users` ORDER BY `id` DESC;

// ORDER BY multiple columns
q := NewUserSQL().Select().
    OrderByName(sqlla.Asc).
    OrderByCreatedAt(sqlla.Desc)
// Generates: SELECT ... FROM `users` ORDER BY `name` ASC, `created_at` DESC;

// Combining clauses
q := NewUserSQL().Select().
    Name("%John%", sqlla.OpLike).
    OrderByCreatedAt(sqlla.Desc).
    Limit(10).
    Offset(20)
// Generates: SELECT ... FROM `users` WHERE `name` LIKE ? ORDER BY `created_at` DESC LIMIT 10 OFFSET 20;
```

### JOIN Operations

`JoinClause` and `AdditionalWhereClause` take SQL fragments as they are, so never build them from user input. Pass values as arguments instead:

```go
q := NewUserSQL().Select().
    TableAlias("u").
    JoinClause("INNER JOIN posts AS p ON u.id = p.user_id").
    Name("John").
    AdditionalWhereClause("AND p.title = ?", "Hello")
// Generates: SELECT ... FROM `users` AS `u` INNER JOIN posts AS p ON u.id = p.user_id WHERE `u`.`name` = ? AND p.title = ?;
```

With the PostgreSQL dialect, `AdditionalWhereClause` takes a function instead, which receives the number of placeholders used so far and returns the clause, the new number and the arguments.

### GROUP BY Operations

```go
q := NewUserSQL().Select().
    SetColumns("name", "COUNT(id)").
    GroupBy("name")
// Generates: SELECT `name`, COUNT(id) FROM `users` GROUP BY `name`;
```

Run such a query with `ToSql`, because the ORM-style methods always select the columns of the table.

## Plugin System

Plugins add methods to the generated code. Enable them with `//sqlla:plugin` comments next to `//sqlla:table`; the output goes to `<table>.plugin.gen.go`:

```go
//sqlla:table users
//sqlla:plugin count
//sqlla:plugin timeHooks create=CreatedAt,UpdatedAt update=UpdatedAt
//sqlla:plugin slice columns=ID,Name keyBy=ID groupBy=Name
type User struct {
    // ...
}

//sqlla:table posts
//sqlla:plugin relations key=UserID:User.ID method=Author
//sqlla:plugin slice
//sqlla:plugin table get=ID list=UserID
type Post struct {
    ID     int64  `db:"id,primarykey,autoincrement"`
    UserID int64  `db:"user_id"`
    Title  string `db:"title"`
}
```

You can also write your own plugins as [text/template](https://pkg.go.dev/text/template) files and pass them with `--plugins`. See [`_example/plugins`](_example/plugins) for an example.

### Count Plugin

Adds `CountContext` to SELECT queries:

```go
n, err := NewUserSQL().Select().Name("%John%", sqlla.OpLike).CountContext(ctx, db, "id")
// Generates: SELECT COUNT(id) FROM `users` WHERE `name` LIKE ?;
```

### TimeHooks Plugin

Sets the current time automatically. `create` lists the fields to set on INSERT, `update` the fields to set on UPDATE, and `sameOnUpdate` the fields to overwrite with the inserted value on `ON DUPLICATE KEY UPDATE` (MySQL).

### Slice Plugin

Adds a slice type with helpers. `columns` adds a method that collects a field, `keyBy` and `groupBy` add methods that build maps:

```go
var users Users
users.IDS()             // []int64
users.AssociateByIDS()  // map[int64]*User
users.GroupByNames()    // map[string]Users
```

### Relations Plugin

Adds a method that fetches the related row. `key` has the form `Field:OtherStruct.Field`, and `method` is the method name:

```go
author, err := post.Author(ctx, db) // *User
```

### Table Plugin

Adds a table type with shortcuts. `get` adds methods that fetch one row, `list` methods that fetch several rows, and `create` methods that insert rows. Join fields with `&` to use several of them as the condition. This plugin needs the slice plugin on the same table.

```go
post, err := NewPostTable().GetByID(ctx, db, 1)         // *Post
posts, err := NewPostTable().ListByUserID(ctx, db, 1)   // Posts
```

## Database Support

### MySQL

MySQL is the default dialect. No special configuration is needed:

```go
//go:generate go tool sqlla
```

MySQL-specific features:

```go
q := NewUserSQL().Insert().
    ValueID(1).
    ValueName("John").
    OnDuplicateKeyUpdate().
    SameOnUpdateName()
// Generates: INSERT INTO `users` (`id`,`name`) VALUES (?,?) ON DUPLICATE KEY UPDATE `name` = VALUES(`name`);
```

### SQLite

SQLite uses the same generated code as MySQL, so the MySQL-specific features above are not available at run time.

### PostgreSQL

For PostgreSQL, specify the dialect:

```go
//go:generate go tool sqlla --dialect=postgresql
```

PostgreSQL-specific features:

```go
// ON CONFLICT DO UPDATE
q := NewUserSQL().Insert().
    ValueID(1).
    ValueName("John").
    OnConflictDoUpdate("id").
    SameOnUpdateName()
// Generates: INSERT INTO "users" ("id","name") VALUES ($1,$2) ON CONFLICT (id) DO UPDATE SET "name" = "excluded"."name";

// INSERT and UPDATE return the full rows by using RETURNING
user, err := NewUserSQL().Insert().ValueName("John").ExecContext(ctx, db)
users, err := NewUserSQL().Update().SetName("Jane").WhereID(1).ExecContext(ctx, db)
```

The pgvector operators are available as `sqlla.OpPgvectorL2`, `sqlla.OpPgvectorCosine` and others. Use `sqlla.NewOrderWithOperator` to order by distance:

```go
q := NewItemSQL().Select().
    OrderByEmbedding(sqlla.NewOrderWithOperator(sqlla.OpPgvectorCosine, vector, sqlla.Asc)).
    Limit(10)
// Generates: SELECT ... FROM "items" ORDER BY "embedding" <=> $1 ASC LIMIT 10;
```

## Migrating from v2

See [docs/migration-v3.md](docs/migration-v3.md).

## Design Principles

sqlla follows these design principles:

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
