package core

import (
	"context"
	"fmt"
)

type EnumType struct {
	Name   string
	Labels []string
}

// EnumTypesInNamespace lists the named enum types and their labels in
// declaration order. Enum instances, such as inline column enums, are not
// named types that a generator can declare.
func (c *Catalog) EnumTypesInNamespace(namespaceOID int64) ([]EnumType, error) {
	ctx := context.Background()
	rows, err := c.q.ListEnumTypesInNamespace(ctx, namespaceOID)
	if err != nil {
		return nil, fmt.Errorf("list enums in namespace %d: %w", namespaceOID, err)
	}
	enums := make([]EnumType, 0, len(rows))
	for _, row := range rows {
		args, err := c.q.TypeArgs(ctx, row.Oid)
		if err != nil {
			return nil, fmt.Errorf("enum %q: %w", row.Name, err)
		}
		enum := EnumType{Name: row.Name}
		for _, arg := range args {
			if arg.StringValue.Valid {
				enum.Labels = append(enum.Labels, arg.StringValue.String)
			}
		}
		enums = append(enums, enum)
	}
	return enums, nil
}
