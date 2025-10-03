package resource

import "github.com/cccteam/ccc/accesstypes"

type SortDirection string

const (
	SortAscending  SortDirection = "asc"
	SortDescending SortDirection = "desc"
)

type SortField struct {
	Field     accesstypes.Field
	Direction SortDirection
}
