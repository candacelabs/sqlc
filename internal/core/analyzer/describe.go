package analyzer

import (
	"fmt"

	"github.com/sqlc-dev/sqlc/internal/core"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

func (a *analyzer) bindDescribe(ref *ast.DescribeRef) (scopeRel, error) {
	s, ok := ref.Query.(*ast.SelectStmt)
	if !ok {
		return scopeRel{}, fmt.Errorf("DESCRIBE: unsupported query %T", ref.Query)
	}

	// The input determines the metadata rows, while DESCRIBE always
	// returns the same six VARCHAR columns. Analyze the input to resolve
	// its parameters, including those in DESCRIBE SELECT.
	if _, err := a.subquery(s); err != nil {
		return scopeRel{}, fmt.Errorf("DESCRIBE: %w", err)
	}

	t := a.namedType("varchar")
	rel := scopeRel{}
	for i, name := range []string{"column_name", "column_type", "null", "key", "default", "extra"} {
		rel.cols = append(rel.cols, core.ClassColumn{
			Name: name, TypeOID: t.typeOID, Type: t.expr, NotNull: i < 3,
		})
	}
	return rel, nil
}
