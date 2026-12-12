package field_test

import (
	"testing"

	"gorm.io/cli/gorm/field"
	"gorm.io/gorm/clause"
)

// Compile-time: a field is a typed clause.Column, so it must satisfy
// clause.Expression with its Build method.
var _ clause.Expression = field.Field[int]{}
var _ clause.Expression = (*field.Field[int])(nil)

func TestField_Build(t *testing.T) {
	tests := []struct {
		name  string
		field field.Field[int]
		want  string
	}{
		{
			name:  "column without table qualifier",
			field: field.Field[int]{}.WithColumn("age"),
			want:  "`age`",
		},
		{
			name:  "column with table qualifier",
			field: field.Field[int]{}.WithColumn("age").WithTable("users"),
			want:  "`users`.`age`",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := renderSQL(t, tt.field); got != tt.want {
				t.Fatalf("Build() = %s, want %s", got, tt.want)
			}
		})
	}
}

// The capability the Build method exists for: compare a column against
// another column through the existing *Expr methods.
func TestField_EqExpr_withField(t *testing.T) {
	score := field.Field[int]{}.WithColumn("score")
	bonus := field.Field[int]{}.WithColumn("bonus").WithTable("rewards")

	expr := score.EqExpr(bonus)

	want := "`score` = `rewards`.`bonus`"
	if got := renderSQL(t, expr); got != want {
		t.Fatalf("EqExpr(field) = %s, want %s", got, want)
	}
}

// Compile-time: every exported field type satisfies clause.Expression.
var _ clause.Expression = field.Number[int]{}
var _ clause.Expression = field.String{}
var _ clause.Expression = field.Bool{}
var _ clause.Expression = field.Time{}
var _ clause.Expression = field.Bytes{}

func TestTypedFields_Build(t *testing.T) {
	tests := []struct {
		name string
		expr func() clause.Expression
		want string
	}{
		{
			name: "Number[T]",
			expr: func() clause.Expression { return field.Number[int]{}.WithColumn("age") },
			want: "`age`",
		},
		{
			name: "Number[T] with table qualifier",
			expr: func() clause.Expression { return field.Number[int]{}.WithColumn("age").WithTable("users") },
			want: "`users`.`age`",
		},
		{
			name: "String",
			expr: func() clause.Expression { return field.String{}.WithColumn("name") },
			want: "`name`",
		},
		{
			name: "Bool",
			expr: func() clause.Expression { return field.Bool{}.WithColumn("is_active") },
			want: "`is_active`",
		},
		{
			name: "Time",
			expr: func() clause.Expression { return field.Time{}.WithColumn("created_at") },
			want: "`created_at`",
		},
		{
			name: "Bytes",
			expr: func() clause.Expression { return field.Bytes{}.WithColumn("payload") },
			want: "`payload`",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := renderSQL(t, tt.expr()); got != tt.want {
				t.Fatalf("Build() = %s, want %s", got, tt.want)
			}
		})
	}
}
