package ast

// CreateTypeAliasStmt declares a name for an existing SQL type expression.
type CreateTypeAliasStmt struct {
	Tag    NodeTag[CreateTypeAliasStmt] `json:"tag"`
	Name   *TypeName                    `json:"name,omitempty"`
	Target *TypeName                    `json:"target,omitempty"`
}

func (n *CreateTypeAliasStmt) Pos() int {
	return 0
}
