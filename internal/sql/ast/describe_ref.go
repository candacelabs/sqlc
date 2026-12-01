package ast

// DescribeRef exposes a query or table's column metadata as a relation.
type DescribeRef struct {
	Tag   NodeTag[DescribeRef] `json:"tag"`
	Query Node                 `json:"query,omitempty"`
}

func (n *DescribeRef) Pos() int { return -1 }
