package analyzer

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/sqlc-dev/sqlc/internal/core"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
	"github.com/sqlc-dev/sqlc/internal/sql/astutils"
)

type starOutput struct {
	rel         scopeRel
	col         core.ClassColumn
	name        string
	replacement ast.Node
	captures    []string
}

// forEachColumnExpression types an expression once per selected column.
// The AST and SQL text stay intact, including any parameters and aliases.
func (a *analyzer) forEachColumnExpression(expr ast.Node, visit func(starOutput, exprType) error) (bool, error) {
	var stars []*ast.StarExpr
	astutils.Apply(expr, func(c *astutils.Cursor) bool {
		switch n := c.Node().(type) {
		case *ast.SelectStmt, *ast.UnpackExpr:
			return false
		case *ast.StarExpr:
			stars = append(stars, n)
			return false
		default:
			return true
		}
	}, nil)
	if len(stars) == 0 {
		return false, nil
	}

	outputs := make([][]starOutput, len(stars))
	for i, star := range stars {
		cols, err := a.selectStarColumns(star)
		if err != nil {
			return true, err
		}
		if i > 0 && !slices.EqualFunc(outputs[0], cols, func(left, right starOutput) bool {
			return left.rel.alias == right.rel.alias && left.col.Name == right.col.Name
		}) {
			return true, fmt.Errorf("COLUMNS expressions in a single expression must select the same columns")
		}
		outputs[i] = cols
	}

	previous := a.columnStars
	a.columnStars = make(map[*ast.StarExpr]starOutput, len(stars))
	defer func() { a.columnStars = previous }()
	for j, col := range outputs[0] {
		for i, star := range stars {
			a.columnStars[star] = outputs[i][j]
		}
		t, err := a.typeExpr(expr)
		if err != nil {
			return true, err
		}
		if err := visit(col, t); err != nil {
			return true, err
		}
	}
	return true, nil
}

func (a *analyzer) typeExpandedExpr(expr ast.Node) error {
	if expanded, err := a.forEachColumnExpression(expr, func(starOutput, exprType) error { return nil }); expanded || err != nil {
		return err
	}
	_, err := a.typeExpr(expr)
	return err
}

func (a *analyzer) projectModifiedStars(rt *ast.ResTarget) (bool, error) {
	return a.forEachColumnExpression(rt.Val, func(item starOutput, t exprType) error {
		name := item.name
		if rt.Name != nil && *rt.Name != "" {
			var err error
			name, err = expandCaptureAlias(*rt.Name, item)
			if err != nil {
				return err
			}
		}
		col := core.Column{
			Name:               name,
			TypeOID:            t.typeOID,
			NotNull:            !t.nullable,
			SourceClassOID:     t.sourceClassOID,
			SourceAttributeOID: t.sourceAttributeOID,
		}
		col.DataType, col.IsArray = a.typeNameOf(t)
		col.Type = a.typeExprOf(t)
		a.decorateSource(&col, t.sourceAttributeOID, t.sourceTableAlias)
		a.qualifyDuplicate(&col, t.sourceTableAlias)
		a.columns = append(a.columns, col)
		return nil
	})
}

var captureRef = regexp.MustCompile(`\\[0-9]`)

func expandCaptureAlias(alias string, item starOutput) (string, error) {
	var missing string
	name := captureRef.ReplaceAllStringFunc(alias, func(ref string) string {
		i, _ := strconv.Atoi(ref[1:])
		if i == 0 {
			return item.col.Name
		}
		if i >= len(item.captures) {
			missing = ref
			return ref
		}
		return item.captures[i]
	})
	if missing != "" {
		return "", fmt.Errorf("COLUMNS alias %q refers to missing capture %s", alias, missing)
	}
	return name, nil
}

func (a *analyzer) selectStarColumns(star *ast.StarExpr) ([]starOutput, error) {
	var available []starOutput
	for _, rel := range a.scope.rels {
		if star.Relation != "" && !strings.EqualFold(rel.alias, star.Relation) {
			continue
		}
		for _, col := range rel.cols {
			if !col.Hidden {
				available = append(available, starOutput{rel: rel, col: col, name: col.Name})
			}
		}
	}
	if len(available) == 0 {
		return nil, fmt.Errorf("column wildcard has no columns in scope")
	}

	excluded := make([]bool, len(available))
	for _, path := range star.Exclude {
		found := false
		for i, col := range available {
			if col.matches(path) {
				excluded[i] = true
				found = true
			}
		}
		if !found {
			return nil, fmt.Errorf("EXCLUDE column %q does not exist", strings.Join(path, "."))
		}
	}

	for _, item := range listItems(star.Replace) {
		target := item.(*ast.ResTarget)
		found := false
		for i, col := range available {
			if !excluded[i] && strings.EqualFold(col.name, *target.Name) {
				available[i].replacement = target.Val
				found = true
			}
		}
		if !found {
			return nil, fmt.Errorf("REPLACE column %q does not exist", *target.Name)
		}
	}
	for _, rename := range star.Rename {
		found := false
		for i, col := range available {
			if !excluded[i] && col.matches(rename.Column) {
				available[i].name = rename.Name
				found = true
			}
		}
		if !found {
			return nil, fmt.Errorf("RENAME column %q does not exist", strings.Join(rename.Column, "."))
		}
	}
	filter, err := makeStarFilter(star)
	if err != nil {
		return nil, err
	}
	var out []starOutput
	for i, col := range available {
		if excluded[i] {
			continue
		}
		match, captures, err := filter(col.col.Name, i+1)
		if err != nil {
			return nil, err
		}
		if match {
			col.captures = captures
			out = append(out, col)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("column wildcard matches no columns")
	}
	return out, nil
}

func (s starOutput) matches(path []string) bool {
	return len(path) > 0 && strings.EqualFold(s.col.Name, path[len(path)-1]) &&
		(len(path) == 1 || strings.EqualFold(s.rel.alias, path[len(path)-2]))
}

type starFilter func(name string, index int) (bool, []string, error)

func makeStarFilter(star *ast.StarExpr) (starFilter, error) {
	if star.Selector == nil {
		return func(string, int) (bool, []string, error) { return true, nil, nil }, nil
	}
	if len(star.LambdaVars) > 0 {
		return func(name string, index int) (bool, []string, error) {
			vars := map[string]any{star.LambdaVars[0]: name}
			if len(star.LambdaVars) > 1 {
				vars[star.LambdaVars[1]] = int64(index)
			}
			result, err := evalStarScalar(star.Selector, vars)
			if err != nil {
				return false, nil, err
			}
			selected, ok := result.(bool)
			if !ok && result != nil {
				return false, nil, fmt.Errorf("COLUMNS lambda must return a boolean")
			}
			return selected, nil, nil
		}, nil
	}
	value, err := evalStarScalar(star.Selector, nil)
	if err != nil {
		return nil, err
	}
	switch v := value.(type) {
	case string:
		pattern, err := regexp.Compile(v)
		if err != nil {
			return nil, fmt.Errorf("COLUMNS pattern: %w", err)
		}
		return func(name string, _ int) (bool, []string, error) {
			m := pattern.FindStringSubmatch(name)
			return m != nil, m, nil
		}, nil
	case []any:
		names := make(map[string]bool, len(v))
		for _, item := range v {
			name, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("COLUMNS requires a list of column names")
			}
			names[strings.ToLower(name)] = true
		}
		return func(name string, _ int) (bool, []string, error) {
			return names[strings.ToLower(name)], nil, nil
		}, nil
	default:
		return nil, fmt.Errorf("COLUMNS requires a string, a list of column names, or a lambda")
	}
}
