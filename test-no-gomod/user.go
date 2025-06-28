package record

import (
	"time"
)

//sqlla:table users
type User struct {
	ID        int64     `db:"id,primarykey,autoincrement"`
	Name      string    `db:"name"`
	Email     string    `db:"email"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}
