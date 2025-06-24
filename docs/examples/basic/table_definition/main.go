package tabledefinition

import (
	"time"

	"github.com/mackee/go-genddl/index"
)

//go:generate go run github.com/mackee/go-sqlla/v2/cmd/sqlla
//go:generate go tool genddl -outpath=./schema.sql -driver=sqlite3

//genddl:table users
//sqlla:table users
type User struct {
	ID        int64     `db:"id,primarykey,autoincrement"`
	Name      string    `db:"name"`
	Email     string    `db:"email"`
	Age       int       `db:"age"`
	IsActive  bool      `db:"is_active"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

func (s User) _schemaIndex(methods index.Methods) []index.Definition {
	return []index.Definition{
		methods.Unique(s.Email),
	}
}