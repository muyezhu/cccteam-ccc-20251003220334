package resource

import (
	"strings"
	"testing"

	"github.com/cccteam/ccc/accesstypes"
)

type SpannerStruct struct {
	Field1 string `spanner:"field1"`
	Field2 string `spanner:"fieldtwo"`
	Field3 int    `spanner:"field3"`
	Field5 string `spanner:"field5"`
	Field4 string `spanner:"field4"`
}

func (SpannerStruct) Resource() accesstypes.Resource {
	return "SpannerStructs"
}

type sortSpannerResource struct {
	Name string `spanner:"name"`
	Age  int    `spanner:"age"`
}

func (sortSpannerResource) Resource() accesstypes.Resource {
	return "SortSpanner"
}

func (sortSpannerResource) DefaultConfig() Config {
	return Config{DBType: SpannerDBType}
}

type sortPostgresResource struct {
	Name string `postgres:"name"`
	Age  int    `postgres:"age"`
}

func (sortPostgresResource) Resource() accesstypes.Resource {
	return "SortPostgres"
}

func (sortPostgresResource) DefaultConfig() Config {
	return Config{DBType: PostgresDBType}
}

func TestQuerySet_SpannerStmt_OrderBy(t *testing.T) {
	t.Parallel()

	q := NewQuerySet(NewResourceMetadata[sortSpannerResource]())
	q.AddField("Name")
	q.SetSort([]SortField{{Field: "Name", Direction: SortAscending}, {Field: "Age", Direction: SortDescending}})

	stmt, err := q.SpannerStmt()
	if err != nil {
		t.Fatalf("SpannerStmt() error = %v", err)
	}

	if !strings.Contains(stmt.Statement.SQL, "ORDER BY `name` ASC, `age` DESC") {
		t.Fatalf("ORDER BY clause missing or incorrect: %s", stmt.Statement.SQL)
	}
}

func TestQuerySet_PostgresStmt_OrderBy(t *testing.T) {
	t.Parallel()

	q := NewQuerySet(NewResourceMetadata[sortPostgresResource]())
	q.AddField("Name")
	q.SetSort([]SortField{{Field: "Name", Direction: SortAscending}, {Field: "Age", Direction: SortDescending}})

	stmt, err := q.PostgresStmt()
	if err != nil {
		t.Fatalf("PostgresStmt() error = %v", err)
	}

	if !strings.Contains(stmt.SQL, `ORDER BY "name" ASC, "age" DESC`) {
		t.Fatalf("ORDER BY clause missing or incorrect: %s", stmt.SQL)
	}
}

// func TestQuerySet_Columns(t *testing.T) {
// 	t.Parallel()

// 	type args struct {
// 		patchSet *resource.PatchSet
// 	}
// 	tests := []struct {
// 		name string
// 		args args
// 		want Columns
// 	}{
// 		{
// 			name: "multiple fields in patchSet",
// 			args: args{
// 				patchSet: resource.NewPatchSet(resource.NewRow[SpannerStruct]()).
// 					Set("Field2", "apple").
// 					Set("Field3", 10),
// 			},
// 			want: "fieldtwo, field3",
// 		},
// 		{
// 			name: "multiple fields not in sorted order",
// 			args: args{
// 				patchSet: resource.NewPatchSet(resource.NewRow[SpannerStruct]()).
// 					Set("Field4", "apple").
// 					Set("Field5", "bannana"),
// 			},
// 			want: "field5, field4",
// 		},
// 	}
// 	for _, tt := range tests {
// 		tt := tt
// 		t.Run(tt.name, func(t *testing.T) {
// 			t.Parallel()

// 			got, _ := tm.Columns(tt.args.patchSet.QuerySet())
// 			if got != tt.want {
// 				t.Errorf("Patcher.Columns() = (%v),  want (%v)", got, tt.want)
// 			}
// 		})
// 	}
// }

// type PostgresStruct struct {
// 	Field1 string `db:"field1"`
// 	Field2 string `db:"fieldtwo"`
// 	Field3 int    `db:"field3"`
// 	Field5 string `db:"field5"`
// 	Field4 string `db:"field4"`
// }

// func (PostgresStruct) Resource() accesstypes.Resource {
// 	return "PostgresStructs"
// }

// func TestPatcher_Postgres_Columns(t *testing.T) {
// 	t.Parallel()

// 	type args struct {
// 		patchSet *resource.PatchSet
// 	}
// 	tests := []struct {
// 		name string
// 		args args
// 		want Columns
// 	}{
// 		{
// 			name: "multiple fields in patchSet",
// 			args: args{
// 				patchSet: resource.NewPatchSet(resource.NewRow[PostgresStruct]()).
// 					Set("Field2", "apple").
// 					Set("Field3", 10),
// 			},
// 			want: `"fieldtwo", "field3"`,
// 		},
// 		{
// 			name: "multiple fields not in sorted order",
// 			args: args{
// 				patchSet: resource.NewPatchSet(resource.NewRow[PostgresStruct]()).
// 					Set("Field4", "apple").
// 					Set("Field5", "bannana"),
// 			},
// 			want: `"field5", "field4"`,
// 		},
// 	}
// 	for _, tt := range tests {
// 		tt := tt
// 		t.Run(tt.name, func(t *testing.T) {
// 			t.Parallel()

// 			got, _ := tm.Columns(tt.args.patchSet.QuerySet())
// 			if got != tt.want {
// 				t.Errorf("Patcher.Columns() = (%v),  want (%v)", got, tt.want)
// 			}
// 		})
// 	}
// }
