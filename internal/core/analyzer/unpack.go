package analyzer

import (
	"fmt"
	"slices"

	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

// unpackedColumn is a typed argument synthesized during function analysis.
// The actual SQL and its AST keep the original UNPACK expression.
type unpackedColumn struct {
	typ exprType
}

func (*unpackedColumn) Pos() int { return -1 }

func (a *analyzer) unpackColumnArgs(list *ast.List) ([]ast.Node, error) {
	args := listItems(list)
	first := slices.IndexFunc(args, func(arg ast.Node) bool {
		_, ok := arg.(*ast.UnpackExpr)
		return ok
	})
	if first < 0 {
		return args, nil
	}
	out := slices.Clone(args[:first])
	for _, arg := range args[first:] {
		unpack, ok := arg.(*ast.UnpackExpr)
		if !ok {
			out = append(out, arg)
			continue
		}
		expanded, err := a.forEachColumnExpression(unpack.Value, func(_ starOutput, t exprType) error {
			out = append(out, &unpackedColumn{typ: t})
			return nil
		})
		if err != nil {
			return nil, err
		}
		if !expanded {
			return nil, fmt.Errorf("UNPACK requires a COLUMNS expression")
		}
	}
	return out, nil
}
