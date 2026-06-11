package golang

import (
	"github.com/sqlc-dev/sqlc/internal/codegen/golang/go_type"
	"github.com/sqlc-dev/sqlc/internal/plugin"
)

func GoType(settings *plugin.GenGoSettings, col *plugin.Column) string {
	if settings.EmitPointersForNullTypes && !col.NotNull {
		return go_type.PointerType(col)
	}
	return go_type.Type(col)
}