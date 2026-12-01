package analyzer

import (
	"fmt"
	"strings"

	"github.com/sqlc-dev/sqlc/internal/core"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
	"github.com/sqlc-dev/sqlc/internal/sql/astutils"
)

func (a *analyzer) bindPivot(ref *ast.PivotRef) (scopeRel, error) {
	scope := &scope{}
	defer a.binding(scope)()
	if err := a.appendFromItem(scope, ref.Source); err != nil {
		return scopeRel{}, fmt.Errorf("PIVOT: %w", err)
	}
	if err := a.typeJoinConditions(ref.Source); err != nil {
		return scopeRel{}, fmt.Errorf("PIVOT: %w", err)
	}

	keys := []string{""}
	used := make(map[string]bool)
	dynamic := false
	for _, item := range listItems(ref.Columns) {
		pivot := item.(*ast.PivotColumn)
		for _, expr := range listItems(pivot.Expressions) {
			if _, err := a.typeExpr(expr); err != nil {
				return scopeRel{}, fmt.Errorf("PIVOT ON: %w", err)
			}
			pivotUsedColumns(expr, used)
		}
		values := pivot.Values
		if pivot.Enum != "" {
			var err error
			values, err = a.pivotEnumValues(pivot.Enum)
			if err != nil {
				return scopeRel{}, err
			}
		}
		if len(values) == 0 {
			dynamic = true
			keys = nil
		}
		keys = combinePivotKeys(keys, values)
	}

	var aggregates []core.ClassColumn
	for _, item := range listItems(ref.Aggregates) {
		agg := item.(*ast.ResTarget)
		t, err := a.typeExpr(agg.Val)
		if err != nil {
			return scopeRel{}, fmt.Errorf("PIVOT aggregate: %w", err)
		}
		pivotUsedColumns(agg.Val, used)
		aggName := ""
		if agg.Name != nil {
			aggName = "_" + *agg.Name
		}
		// Values such as SUM and MIN are NULL when a group has no rows
		// for a key. COUNT is zero for such a group.
		call, ok := agg.Val.(*ast.FuncCall)
		notNull := ok && funcCallName(call) == "count"
		aggregates = append(aggregates, core.ClassColumn{
			Name: aggName, TypeOID: t.typeOID, Type: a.exprOf(t), NotNull: notNull,
		})
	}

	result := scopeRel{keepStar: true, dynamic: dynamic}
	if len(ref.GroupBy) == 0 {
		for _, rel := range scope.rels {
			for _, col := range rel.cols {
				if !col.Hidden && !used[col.Name] {
					result.cols = append(result.cols, col)
				}
			}
		}
	} else {
		for _, name := range ref.GroupBy {
			_, col, ok, err := scope.resolveColumn("", name)
			if err != nil {
				return scopeRel{}, err
			}
			if !ok {
				return scopeRel{}, fmt.Errorf("PIVOT GROUP BY: unknown column %q", name)
			}
			result.cols = append(result.cols, col)
		}
	}
	names := make(map[string]bool)
	for _, col := range result.cols {
		names[strings.ToLower(col.Name)] = true
	}
	for _, key := range keys {
		for _, col := range aggregates {
			base := strings.ToLower(key + col.Name)
			col.Name = base
			for suffix := 1; names[col.Name]; suffix++ {
				col.Name = fmt.Sprintf("%s_%d", base, suffix)
			}
			names[col.Name] = true
			result.cols = append(result.cols, col)
		}
	}
	if ref.Alias != nil {
		if ref.Alias.Aliasname != nil {
			result.alias = *ref.Alias.Aliasname
		}
		renameColumns(&result, ref.Alias.Colnames)
	}
	return result, nil
}

func pivotUsedColumns(n ast.Node, used map[string]bool) {
	astutils.Apply(n, func(c *astutils.Cursor) bool {
		if ref, ok := c.Node().(*ast.ColumnRef); ok {
			fields := flattenFields(ref.Fields)
			if len(fields) > 0 {
				used[fields[len(fields)-1]] = true
			}
		}
		return true
	}, nil)
}

func combinePivotKeys(prefixes, values []string) []string {
	out := make([]string, 0, len(prefixes)*len(values))
	for _, prefix := range prefixes {
		for _, value := range values {
			name := value
			if prefix != "" {
				name = prefix + "_" + value
			}
			if name == "" {
				name = "''"
			}
			out = append(out, name)
		}
	}
	return out
}

func (a *analyzer) pivotEnumValues(name string) ([]string, error) {
	found, ok := a.cat.LookupTypeExpr(&core.TypeExpr{Name: name})
	if !ok {
		return nil, fmt.Errorf("PIVOT IN: enum %q does not exist", name)
	}
	info, err := a.cat.LookupType(found.OID)
	if err != nil {
		return nil, err
	}
	if info.Typtype != "e" {
		return nil, fmt.Errorf("PIVOT IN: %q is not an enum with static labels", name)
	}
	enums, err := a.cat.EnumTypesInNamespace(info.NamespaceOID)
	if err != nil {
		return nil, err
	}
	for _, enum := range enums {
		if enum.Name == info.Name {
			return enum.Labels, nil
		}
	}
	return nil, fmt.Errorf("PIVOT IN: enum %q has no declared labels", name)
}
