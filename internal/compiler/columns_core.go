package compiler

import (
	"fmt"

	"github.com/sqlc-dev/sqlc/internal/core"
	"github.com/sqlc-dev/sqlc/internal/sql/preprocess"
	"github.com/sqlc-dev/sqlc/internal/sql/sqlerr"
)

func coreResultColumns(result core.PrepareResult, embeds preprocess.EmbedSet) ([]*Column, error) {
	cols := make([]*Column, 0, len(result.Columns))
	if len(embeds) == 0 {
		for _, col := range result.Columns {
			cols = append(cols, coreColumn(col))
		}
		return cols, nil
	}

	byColumn := make(map[int]core.StarExpansion, len(embeds))
	seen := make(map[int]bool, len(embeds))
	for _, star := range result.Stars {
		if _, ok := embeds.Find(star.Location); !ok {
			continue
		}
		if star.ResultColumn < 0 || len(star.Columns) == 0 {
			return nil, &sqlerr.Error{Location: star.Location, Message: "sqlc.embed requires a table in the result projection"}
		}
		byColumn[star.ResultColumn] = star
		seen[star.Location] = true
	}
	for _, embed := range embeds {
		if !seen[embed.Location] {
			return nil, &sqlerr.Error{Location: embed.Location, Message: fmt.Sprintf("could not resolve %s", embed.Orig())}
		}
	}
	for i := 0; i < len(result.Columns); {
		col := coreColumn(result.Columns[i])
		star, ok := byColumn[i]
		if !ok {
			cols = append(cols, col)
			i++
			continue
		}
		if col.Table == nil || result.Columns[i].SourceClassOID == 0 {
			return nil, &sqlerr.Error{Location: star.Location, Message: "sqlc.embed requires a catalog table"}
		}
		cols = append(cols, &Column{Name: col.Table.Name, EmbedTable: col.Table})
		i += len(star.Columns)
	}
	return cols, nil
}
