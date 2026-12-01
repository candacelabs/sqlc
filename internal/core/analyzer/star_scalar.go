package analyzer

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

// evalStarScalar evaluates the static subset used by COLUMNS filters over
// column names and their ordinal positions. It never reads rows or executes
// arbitrary SQL during generation.
func evalStarScalar(node ast.Node, vars map[string]any) (any, error) {
	switch n := node.(type) {
	case *ast.A_Const:
		switch v := n.Val.(type) {
		case *ast.String:
			return v.Str, nil
		case *ast.Integer:
			return v.Ival, nil
		case *ast.Boolean:
			return v.Boolval, nil
		case *ast.Null:
			return nil, nil
		}
	case *ast.ColumnRef:
		fields := flattenFields(n.Fields)
		if len(fields) == 1 {
			if value, ok := vars[fields[0]]; ok {
				return value, nil
			}
		}
	case *ast.A_ArrayExpr:
		return evalStarArgs(n.Elements, vars)
	case *ast.FuncCall:
		args, err := evalStarArgs(n.Args, vars)
		if err != nil {
			return nil, err
		}
		return evalStarFunc(funcCallName(n), args)
	case *ast.A_Expr:
		left, err := evalStarScalar(n.Lexpr, vars)
		if err != nil {
			return nil, err
		}
		right, err := evalStarScalar(n.Rexpr, vars)
		if err != nil {
			return nil, err
		}
		return evalStarOperator(opNameFromList(n.Name), left, right)
	case *ast.BoolExpr:
		args, err := evalStarArgs(n.Args, vars)
		if err != nil {
			return nil, err
		}
		want := n.Boolop == ast.BoolExprTypeAnd
		unknown := false
		for _, arg := range args {
			if arg == nil {
				unknown = true
				continue
			}
			item, ok := arg.(bool)
			if !ok {
				return nil, fmt.Errorf("COLUMNS lambda boolean operand has type %T", arg)
			}
			if n.Boolop == ast.BoolExprTypeNot {
				return !item, nil
			}
			if item != want {
				return !want, nil
			}
		}
		if unknown {
			return nil, nil
		}
		return want, nil
	case *ast.In:
		value, err := evalStarScalar(n.Expr, vars)
		if err != nil || value == nil {
			return nil, err
		}
		args, err := evalStarArgs(&ast.List{Items: n.List}, vars)
		if err != nil {
			return nil, err
		}
		for _, arg := range args {
			eq, err := evalStarOperator("=", value, arg)
			if err != nil {
				return nil, err
			}
			if eq == true {
				return !n.Not, nil
			}
		}
		if slices.ContainsFunc(args, func(value any) bool { return value == nil }) {
			return nil, nil
		}
		return n.Not, nil
	}
	return nil, fmt.Errorf("COLUMNS selector must be statically evaluable, found %T", node)
}

func evalStarArgs(args *ast.List, vars map[string]any) ([]any, error) {
	items := listItems(args)
	values := make([]any, 0, len(items))
	for _, item := range items {
		got, err := evalStarScalar(item, vars)
		if err != nil {
			return nil, err
		}
		values = append(values, got)
	}
	return values, nil
}

func evalStarFunc(name string, args []any) (any, error) {
	if name == "list_value" {
		return args, nil
	}
	if slices.ContainsFunc(args, func(value any) bool { return value == nil }) {
		return nil, nil
	}
	if len(args) == 1 {
		if s, ok := args[0].(string); ok {
			switch name {
			case "lower", "lcase":
				return strings.ToLower(s), nil
			case "upper", "ucase":
				return strings.ToUpper(s), nil
			case "length", "len", "char_length", "character_length":
				return int64(utf8.RuneCountInString(s)), nil
			}
		}
	}
	if len(args) == 2 {
		left, leftOK := args[0].(string)
		right, rightOK := args[1].(string)
		if leftOK && rightOK {
			switch name {
			case "contains":
				return strings.Contains(left, right), nil
			case "starts_with", "prefix":
				return strings.HasPrefix(left, right), nil
			case "ends_with", "suffix":
				return strings.HasSuffix(left, right), nil
			case "regexp_matches":
				return regexp.MatchString(right, left)
			case "regexp_full_match":
				return regexp.MatchString("^(?:"+right+")$", left)
			}
		}
	}
	return nil, fmt.Errorf("COLUMNS selector cannot statically evaluate %s()", name)
}

func evalStarOperator(op string, left, right any) (any, error) {
	if left == nil || right == nil {
		return nil, nil
	}
	var order int
	var comparable bool
	switch l := left.(type) {
	case string:
		r, ok := right.(string)
		if !ok {
			break
		}
		switch op {
		case "||":
			return l + r, nil
		case "~~", "!~~", "~~*", "!~~*":
			pattern := strings.NewReplacer("%", ".*", "_", ".").Replace(regexp.QuoteMeta(r))
			flags := "(?s)"
			if strings.HasSuffix(op, "*") {
				flags = "(?is)"
			}
			matches, err := regexp.MatchString(flags+"^"+pattern+"$", l)
			return matches != strings.HasPrefix(op, "!"), err
		}
		order, comparable = strings.Compare(l, r), true
	case int64:
		r, ok := right.(int64)
		if !ok {
			break
		}
		switch op {
		case "+":
			return l + r, nil
		case "-":
			return l - r, nil
		case "%":
			if r == 0 {
				return nil, nil
			}
			return l % r, nil
		}
		order, comparable = cmp.Compare(l, r), true
	}
	switch {
	case !comparable:
		return nil, fmt.Errorf("COLUMNS selector cannot compare %T to %T", left, right)
	case op == "=" || op == "==":
		return order == 0, nil
	case op == "!=" || op == "<>":
		return order != 0, nil
	case op == ">":
		return order > 0, nil
	case op == ">=":
		return order >= 0, nil
	case op == "<":
		return order < 0, nil
	case op == "<=":
		return order <= 0, nil
	}
	return nil, fmt.Errorf("COLUMNS selector cannot statically evaluate %q", op)
}
