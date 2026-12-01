package ast

// PivotRef produces columns from aggregate expressions and pivot keys.
type PivotRef struct {
	Tag        NodeTag[PivotRef] `json:"tag"`
	Source     Node              `json:"source,omitempty"`
	Columns    *List             `json:"columns,omitempty"`
	Aggregates *List             `json:"aggregates,omitempty"`
	GroupBy    []string          `json:"group_by,omitempty"`
	Alias      *Alias            `json:"alias,omitempty"`
	Location   int               `json:"location"`
}

func (n *PivotRef) Pos() int { return n.Location }

type PivotColumn struct {
	Tag         NodeTag[PivotColumn] `json:"tag"`
	Expressions *List                `json:"expressions,omitempty"`
	Values      []string             `json:"values,omitempty"`
	Enum        string               `json:"enum,omitempty"`
}

func (n *PivotColumn) Pos() int { return n.Expressions.Pos() }
