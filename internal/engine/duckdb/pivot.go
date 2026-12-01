package duckdb

import (
	"slices"
	"strconv"
	"strings"

	dw "github.com/sqlc-dev/darkwing/ast"

	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

func (c *cc) convertPivotRef(t *dw.PivotRef) *ast.PivotRef {
	pivot := &ast.PivotRef{
		Source:     c.convertTableRef(t.Source),
		Columns:    &ast.List{},
		Aggregates: &ast.List{},
		GroupBy:    starColumnPath(t.GroupBy),
		Alias:      c.convertAlias(t.Alias, t.ColumnNameAlias),
		Location:   t.Pos(),
	}
	for _, agg := range t.Aggregates {
		target := c.convertResTarget(agg)
		if target.Name == nil && len(t.Aggregates) > 1 {
			name := pivotExprName(agg)
			target.Name = &name
		}
		pivot.Aggregates.Items = append(pivot.Aggregates.Items, target)
	}
	for _, col := range t.Pivots {
		n := &ast.PivotColumn{Expressions: &ast.List{}, Enum: identifier(col.PivotEnum)}
		for _, expr := range col.PivotExpressions {
			n.Expressions.Items = append(n.Expressions.Items, c.convertExpr(expr))
		}
		n.Values = pivotEntryNames(col.Entries)
		if col.Subquery != nil {
			if names, ok := literalPivotQuery(col.Subquery.Node); ok {
				slices.Sort(names)
				n.Values = slices.Compact(names)
			}
		}
		pivot.Columns.Items = append(pivot.Columns.Items, n)
	}
	return pivot
}

func pivotEntryNames(entries []dw.PivotColumnEntry) []string {
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if len(entry.Values) == 0 {
			return nil // An unevaluated expression cannot define a static column.
		}
		name := entry.Alias
		if name == "" {
			var parts []string
			for _, value := range entry.Values {
				parts = append(parts, pivotLiteralName(value))
			}
			name = strings.Join(parts, "_")
		}
		if name == "" {
			name = "''"
		}
		names = append(names, name)
	}
	return names
}

// A literal query has a known shape without a database. Other IN (SELECT ...)
// clauses, like PIVOT without IN, get their names from the data.
func literalPivotQuery(query dw.QueryNode) ([]string, bool) {
	switch n := query.(type) {
	case *dw.SetOperationNode:
		if n.SetOpType != dw.SetOpUnion || len(n.Modifiers) > 0 {
			return nil, false
		}
		var values []string
		for _, child := range n.Inputs {
			part, ok := literalPivotQuery(child)
			if !ok {
				return nil, false
			}
			values = append(values, part...)
		}
		return values, true
	case *dw.SelectNode:
		if len(n.Modifiers) > 0 || n.Where != nil || len(n.SelectList) != 1 ||
			len(n.GroupExpressions) != 0 || n.Having != nil || n.Qualify != nil {
			return nil, false
		}
		switch from := n.FromTable.(type) {
		case nil, *dw.EmptyTableRef:
			lit, ok := n.SelectList[0].(*dw.ConstantExpression)
			if !ok {
				return nil, false
			}
			return []string{pivotLiteralName(lit.Value)}, true
		case *dw.ExpressionListRef:
			if !isBareStar(n.SelectList) {
				return nil, false
			}
			var values []string
			for _, row := range from.Values {
				if len(row) != 1 {
					return nil, false
				}
				lit, ok := row[0].(*dw.ConstantExpression)
				if !ok {
					return nil, false
				}
				values = append(values, pivotLiteralName(lit.Value))
			}
			return values, true
		}
	}
	return nil, false
}

func pivotLiteralName(value dw.Value) string {
	if value.IsNull {
		return "NULL"
	}
	switch value.Kind {
	case dw.ValueBool:
		return strconv.FormatBool(value.Bool)
	case dw.ValueInt64:
		name := strconv.FormatInt(value.Int64, 10)
		if value.Type.ID == "DECIMAL" {
			return decimalString(name, value.Type.Scale)
		}
		return name
	case dw.ValueHugeint:
		name := hugeintString(value.Hugeint)
		if value.Type.ID == "DECIMAL" {
			return decimalString(name, value.Type.Scale)
		}
		return name
	case dw.ValueDouble:
		return strconv.FormatFloat(value.Float64, 'g', -1, 64)
	case dw.ValueString:
		return value.Str
	default:
		return "NULL"
	}
}

// For several USING expressions DuckDB appends the aggregate names. Provide
// the same names for ordinary function calls and operators so a surrounding
// SELECT can address the generated columns.
func pivotExprName(expr dw.Expr) string {
	switch n := expr.(type) {
	case *dw.ColumnRefExpression:
		parts := make([]string, len(n.ColumnNames))
		for i, name := range n.ColumnNames {
			parts[i] = pivotIdentifier(name)
		}
		return strings.Join(parts, ".")
	case *dw.FunctionExpression:
		args := make([]string, len(n.Arguments))
		for i, arg := range n.Arguments {
			args[i] = pivotExprName(arg.Expr)
		}
		if n.IsOperator && len(args) == 2 {
			return "(" + args[0] + " " + n.FunctionName + " " + args[1] + ")"
		}
		prefix := ""
		if n.Distinct {
			prefix = "DISTINCT "
		}
		return n.FunctionName + "(" + prefix + strings.Join(args, ", ") + ")"
	case *dw.ConstantExpression:
		if n.Value.Kind == dw.ValueString {
			return "'" + strings.ReplaceAll(n.Value.Str, "'", "''") + "'"
		}
		return pivotLiteralName(n.Value)
	case *dw.CastExpression:
		if n.CastType != nil {
			return "CAST(" + pivotExprName(n.Child) + " AS " + strings.ToUpper(renderTypeExpression(n.CastType)) + ")"
		}
	}
	return "aggregate"
}

func pivotIdentifier(name string) string {
	for i, r := range name {
		if r != '_' && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') &&
			(i == 0 || r < '0' || r > '9') {
			return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
		}
	}
	return name
}
