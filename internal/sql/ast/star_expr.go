package ast

// StarExpr describes a column wildcard with modifiers or used in COLUMNS.
type StarExpr struct {
	Tag        NodeTag[StarExpr] `json:"tag"`
	Relation   string            `json:"relation,omitempty"`
	Columns    bool              `json:"columns,omitempty"`
	Exclude    [][]string        `json:"exclude,omitempty"`
	Replace    *List             `json:"replace,omitempty"`
	Rename     []StarRename      `json:"rename,omitempty"`
	Selector   Node              `json:"selector,omitempty"`
	LambdaVars []string          `json:"lambda_vars,omitempty"`
	Location   int               `json:"location"`
}

type StarRename struct {
	Column []string `json:"column"`
	Name   string   `json:"name"`
}

func (n *StarExpr) Pos() int { return n.Location }
