package duckdb

import (
	dw "github.com/sqlc-dev/darkwing/ast"

	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

func (c *cc) convertModifiedStar(e *dw.StarExpression) ast.Node {
	star := &ast.StarExpr{
		Relation: identifier(e.RelationName),
		Columns:  e.Columns,
		Location: e.Pos(),
	}
	for _, col := range e.ExcludeList {
		star.Exclude = append(star.Exclude, []string{identifier(col)})
	}
	for _, col := range e.QualifiedExcludeList {
		star.Exclude = append(star.Exclude, starColumnPath(col.Path))
	}
	for _, item := range e.ReplaceList {
		if star.Replace == nil {
			star.Replace = &ast.List{}
		}
		name := identifier(item.Key)
		star.Replace.Items = append(star.Replace.Items, &ast.ResTarget{
			Name: &name,
			Val:  c.convertExpr(item.Expr),
		})
	}
	for _, item := range e.RenameList {
		star.Rename = append(star.Rename, ast.StarRename{
			Column: starColumnPath(item.Key.Path),
			Name:   identifier(item.Name),
		})
	}
	if filter, ok := e.Expr.(*dw.FunctionExpression); ok && len(filter.Arguments) == 2 && filter.FunctionName == "list_filter" {
		if lambda, ok := filter.Arguments[1].Expr.(*dw.LambdaExpression); ok {
			star.LambdaVars = starLambdaNames(lambda.LHS)
			star.Selector = c.convertExpr(lambda.Expr)
			return star
		}
	}
	star.Selector = c.convertExpr(e.Expr)
	return star
}

func starColumnPath(parts []string) []string {
	out := make([]string, len(parts))
	for i, part := range parts {
		out[i] = identifier(part)
	}
	return out
}

func starLambdaNames(expr dw.Expr) []string {
	switch v := expr.(type) {
	case *dw.ColumnRefExpression:
		if len(v.ColumnNames) == 1 {
			return []string{identifier(v.ColumnNames[0])}
		}
	case *dw.FunctionExpression:
		if v.FunctionName == "row" {
			var names []string
			for _, arg := range v.Arguments {
				names = append(names, starLambdaNames(arg.Expr)...)
			}
			return names
		}
	}
	return nil
}
