package resource

import (
	"testing"

	"github.com/cccteam/ccc/accesstypes"
)

// --- Structs for Spanner tests ---
type SpannerOrderByTestResource struct {
	ID   string `spanner:"id"`
	Name string `spanner:"name"`
	Age  int    `spanner:"age"`
}

func (r SpannerOrderByTestResource) Resource() accesstypes.Resource {
	return "SpannerOrderByTestResources"
}
func (r SpannerOrderByTestResource) DefaultConfig() Config { return Config{DBType: SpannerDBType} }

type SpannerOrderByTestRequest struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

// --- Structs for Postgres tests ---
type PostgresOrderByTestResource struct {
	ID   string `postgres:"id"`
	Name string `postgres:"name"`
	Age  int    `postgres:"age"`
}

func (r PostgresOrderByTestResource) Resource() accesstypes.Resource {
	return "PostgresOrderByTestResources"
}
func (r PostgresOrderByTestResource) DefaultConfig() Config { return Config{DBType: PostgresDBType} }

type PostgresOrderByTestRequest struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func TestQuerySet_orderBy(t *testing.T) {
	t.Run("Spanner", func(t *testing.T) {
		resSet, err := NewResourceSet[SpannerOrderByTestResource, SpannerOrderByTestRequest]()
		if err != nil {
			t.Fatalf("Failed to create spanner resource set: %v", err)
		}
		metadata := resSet.ResourceMetadata()

		tests := []struct {
			name    string
			sorts   []Sort
			want    string
			wantErr bool
		}{
			{"no sorts", []Sort{}, "", false},
			{"single asc", []Sort{{Field: "Name", Direction: SortAsc}}, " ORDER BY `name` ASC", false},
			{"single desc", []Sort{{Field: "Age", Direction: SortDesc}}, " ORDER BY `age` DESC", false},
			{"multiple sorts", []Sort{{Field: "Name", Direction: SortAsc}, {Field: "Age", Direction: SortDesc}}, " ORDER BY `name` ASC, `age` DESC", false},
			{"invalid field", []Sort{{Field: "InvalidField", Direction: SortAsc}}, "", true},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				qSet := NewQuerySet[SpannerOrderByTestResource](metadata)
				qSet.SetSorts(tt.sorts...)

				got, err := qSet.orderBy()
				if (err != nil) != tt.wantErr {
					t.Errorf("QuerySet.orderBy() error = %v, wantErr %v", err, tt.wantErr)
					return
				}
				if got != tt.want {
					t.Errorf("QuerySet.orderBy() = %q, want %q", got, tt.want)
				}
			})
		}
	})

	t.Run("Postgres", func(t *testing.T) {
		resSet, err := NewResourceSet[PostgresOrderByTestResource, PostgresOrderByTestRequest]()
		if err != nil {
			t.Fatalf("Failed to create postgres resource set: %v", err)
		}
		metadata := resSet.ResourceMetadata()

		tests := []struct {
			name    string
			sorts   []Sort
			want    string
			wantErr bool
		}{
			{"no sorts", []Sort{}, "", false},
			{"single asc", []Sort{{Field: "Name", Direction: SortAsc}}, ` ORDER BY "name" ASC`, false},
			{"single desc", []Sort{{Field: "Age", Direction: SortDesc}}, ` ORDER BY "age" DESC`, false},
			{"multiple sorts", []Sort{{Field: "Name", Direction: SortAsc}, {Field: "Age", Direction: SortDesc}}, ` ORDER BY "name" ASC, "age" DESC`, false},
			{"invalid field", []Sort{{Field: "InvalidField", Direction: SortAsc}}, "", true},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				qSet := NewQuerySet[PostgresOrderByTestResource](metadata)
				qSet.SetSorts(tt.sorts...)

				got, err := qSet.orderBy()
				if (err != nil) != tt.wantErr {
					t.Errorf("QuerySet.orderBy() error = %v, wantErr %v", err, tt.wantErr)
					return
				}
				if got != tt.want {
					t.Errorf("QuerySet.orderBy() = %q, want %q", got, tt.want)
				}
			})
		}
	})
}