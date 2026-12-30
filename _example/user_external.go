package example

import "time"

//go:generate go tool sqlla

// +table: user_external
//
//sqlla:plugin slice
//sqlla:plugin table create=Id,UserId,CreatedAt,UpdatedAt
type UserExternal struct {
	Id        uint64    `db:"id,primarykey"`
	UserId    uint64    `db:"user_id"`
	IconImage []byte    `db:"icon_image,null"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}
