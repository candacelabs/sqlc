package compiler

import (
	"fmt"

	"github.com/sqlc-dev/sqlc/internal/core"
	"github.com/sqlc-dev/sqlc/internal/source"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
	"github.com/sqlc-dev/sqlc/internal/sql/astutils"
	"github.com/sqlc-dev/sqlc/internal/sql/sqlerr"
)

// DuckDB can bind a Go slice as a native LIST. Keep the numbered parameter
// even when its length changes between executions.
func duckdbSliceType(col *Column, t *core.TypeExpr) {
	col.IsSqlcSlice = false
	if !t.IsArray() {
		if t == nil {
			t = &core.TypeExpr{Name: "any"}
		}
		t = core.Array(t.WithNullable(false))
	}
	col.TypeExpr = t
	col.IsArray = true
	describeType(col, t)
}

// IN ($n) compares with one scalar. IN (SELECT unnest($n)) compares with the
// members of a bound list. Other forms, such as = ANY($n), bind the list
// directly.
func duckdbSliceEdits(raw *ast.RawStmt, slices map[int]string) ([]source.Edit, error) {
	var edits []source.Edit
	var err error
	astutils.Apply(raw, func(c *astutils.Cursor) bool {
		in, ok := c.Node().(*ast.In)
		if !ok {
			return true
		}
		for _, item := range in.List {
			p, ok := item.(*ast.ParamRef)
			if !ok {
				continue
			}
			if _, ok := slices[p.Location]; !ok {
				continue
			}
			if len(in.List) != 1 {
				err = &sqlerr.Error{Location: p.Location, Message: "sqlc.slice must be the only argument in a DuckDB IN list"}
				return false
			}
			arg := fmt.Sprintf("$%d", p.Number)
			edits = append(edits, source.Edit{
				Location: p.Location - raw.StmtLocation,
				Old:      arg,
				New:      "SELECT unnest(" + arg + ")",
			})
		}
		return true
	}, nil)
	return edits, err
}
