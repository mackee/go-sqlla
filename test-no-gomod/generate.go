//go:build tools

package record

//go:generate go run github.com/mackee/go-sqlla/v3/cmd/sqlla generate --dialect=mysql .
