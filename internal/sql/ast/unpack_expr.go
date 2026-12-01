package ast

// UnpackExpr supplies the selected COLUMNS expressions as separate arguments.
type UnpackExpr struct {
	Tag      NodeTag[UnpackExpr] `json:"tag"`
	Value    Node                `json:"value,omitempty"`
	Location int                 `json:"location"`
}

func (n *UnpackExpr) Pos() int { return n.Location }
