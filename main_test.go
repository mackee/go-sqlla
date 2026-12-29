package sqlla_test

import (
	"os"
	"testing"

	"github.com/mackee/go-sqlla/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunRejectsUnresolvedTypes(t *testing.T) {
	for name, fieldType := range map[string]string{
		"undefined":     "Missing",
		"pointer":       "*Missing",
		"type argument": "sql.Null[Missing]",
		"named":         "Broken",
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("GOWORK", "off")
			t.Chdir(t.TempDir())
			src := `package record

import "database/sql"

var _ sql.NullTime

type Broken Missing

//sqlla:table product
type Product struct {
	Field ` + fieldType + " `db:\"field\"`\n}\n"
			require.NoError(t, os.WriteFile("go.mod", []byte("module example.test/record\n\ngo 1.26\n"), 0o644))
			require.NoError(t, os.WriteFile("schema.go", []byte(src), 0o644))

			err := sqlla.Run(sqlla.Options{From: []string{"schema.go"}, Ext: ".gen.go", Dialect: "mysql"})
			require.ErrorContains(t, err, "cannot resolve type: table=product, field=field")
			assert.ErrorContains(t, err, "undefined: Missing")
			assert.NoFileExists(t, "product.gen.go")
		})
	}
}
