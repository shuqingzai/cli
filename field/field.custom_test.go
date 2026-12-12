package field_test

import (
	"reflect"
	"testing"

	"gorm.io/cli/gorm/field"
	"gorm.io/gorm/clause"
)

// assertExpr renders expr and compares the SQL fragment and bind values.
func assertExpr(t *testing.T, name string, expr clause.Expression, wantSQL string, wantVars []any) {
	t.Helper()
	gotSQL, gotVars := renderExpr(t, expr)
	if gotSQL != wantSQL {
		t.Fatalf("%s: sql = %s, want %s", name, gotSQL, wantSQL)
	}
	if len(gotVars) == 0 && len(wantVars) == 0 {
		return
	}
	if !reflect.DeepEqual(gotVars, wantVars) {
		t.Fatalf("%s: vars = %v, want %v", name, gotVars, wantVars)
	}
}

func TestField_ComparisonExpressions(t *testing.T) {
	age := field.Field[int]{}.WithColumn("age")

	tests := []struct {
		name    string
		expr    clause.Expression
		wantSQL string
		vars    []any
	}{
		{name: "Gt", expr: age.Gt(18), wantSQL: "`age` > ?", vars: []any{18}},
		{name: "Gte", expr: age.Gte(18), wantSQL: "`age` >= ?", vars: []any{18}},
		{name: "Lt", expr: age.Lt(60), wantSQL: "`age` < ?", vars: []any{60}},
		{name: "Lte", expr: age.Lte(60), wantSQL: "`age` <= ?", vars: []any{60}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertExpr(t, tt.name, tt.expr, tt.wantSQL, tt.vars)
		})
	}
}

// *Expr methods accept both fields (via the field's Build method) and
// genuine clause.Expression values, which are inlined as-is.
func TestField_ComparisonWithExpressions(t *testing.T) {
	age := field.Field[int]{}.WithColumn("age")
	score := field.Field[int]{}.WithColumn("score")

	tests := []struct {
		name    string
		expr    clause.Expression
		wantSQL string
	}{
		{name: "GtExpr with field", expr: age.GtExpr(score), wantSQL: "`age` > `score`"},
		{name: "GteExpr with field", expr: age.GteExpr(score), wantSQL: "`age` >= `score`"},
		{name: "LtExpr with field", expr: age.LtExpr(score), wantSQL: "`age` < `score`"},
		{name: "LteExpr with field", expr: age.LteExpr(score), wantSQL: "`age` <= `score`"},
		{name: "GtExpr with raw expression", expr: age.GtExpr(clause.Expr{SQL: "score + 10"}), wantSQL: "`age` > score + 10"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertExpr(t, tt.name, tt.expr, tt.wantSQL, nil)
		})
	}
}

func TestField_PatternExpressions(t *testing.T) {
	name := field.Field[string]{}.WithColumn("name")

	tests := []struct {
		name    string
		expr    clause.Expression
		wantSQL string
		vars    []any
	}{
		{name: "Like", expr: name.Like("%go%"), wantSQL: "`name` LIKE ?", vars: []any{"%go%"}},
		{name: "NotLike", expr: name.NotLike("%go%"), wantSQL: "`name` NOT LIKE ?", vars: []any{"%go%"}},
		{name: "ILike", expr: name.ILike("%go%"), wantSQL: "`name` ILIKE ?", vars: []any{"%go%"}},
		{name: "NotILike", expr: name.NotILike("%go%"), wantSQL: "`name` NOT ILIKE ?", vars: []any{"%go%"}},
		{name: "Regexp", expr: name.Regexp("^go"), wantSQL: "`name` REGEXP ?", vars: []any{"^go"}},
		{name: "NotRegexp", expr: name.NotRegexp("^go"), wantSQL: "`name` NOT REGEXP ?", vars: []any{"^go"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertExpr(t, tt.name, tt.expr, tt.wantSQL, tt.vars)
		})
	}
}

func TestField_RangeAndSetExpressions(t *testing.T) {
	age := field.Field[int]{}.WithColumn("age")

	tests := []struct {
		name    string
		expr    clause.Expression
		wantSQL string
		vars    []any
	}{
		{
			name:    "Between",
			expr:    age.Between(1, 10),
			wantSQL: "(`age` >= ? AND `age` <= ?)",
			vars:    []any{1, 10},
		},
		{
			name:    "In",
			expr:    age.In(1, 2, 3),
			wantSQL: "`age` IN (?,?,?)",
			vars:    []any{1, 2, 3},
		},
		{
			name:    "In without values",
			expr:    age.In(),
			wantSQL: "`age` IN (NULL)",
			vars:    nil,
		},
		{
			name:    "NotIn",
			expr:    age.NotIn(1, 2),
			wantSQL: "`age` NOT IN (?,?)",
			vars:    []any{1, 2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertExpr(t, tt.name, tt.expr, tt.wantSQL, tt.vars)
		})
	}
}

func TestField_ArithmeticAssignments(t *testing.T) {
	age := field.Field[int]{}.WithColumn("age")

	// Compile-time: arithmetic results can be passed to Set(...).
	var _ field.AssignerExpression = age.Incr(1)
	var _ field.AssignerExpression = age.Decr(1)
	var _ field.AssignerExpression = age.Mul(2)
	var _ field.AssignerExpression = age.Div(2)

	tests := []struct {
		name    string
		expr    clause.Expression
		wantSQL string
		vars    []any
	}{
		{name: "Incr", expr: age.Incr(1), wantSQL: "`age` + ?", vars: []any{1}},
		{name: "Decr", expr: age.Decr(1), wantSQL: "`age` - ?", vars: []any{1}},
		{name: "Mul", expr: age.Mul(2), wantSQL: "`age` * ?", vars: []any{2}},
		{name: "Div", expr: age.Div(2), wantSQL: "`age` / ?", vars: []any{2}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertExpr(t, tt.name, tt.expr, tt.wantSQL, tt.vars)
		})
	}
}

// The assignment conversion carries the column as assignment target and the
// arithmetic expression itself as value, so Set renders "age = age + ?".
func TestField_ArithmeticToAssignment(t *testing.T) {
	age := field.Field[int]{}.WithColumn("age")

	assignments := age.Incr(1).Assignments()

	if len(assignments) != 1 {
		t.Fatalf("Assignments() length = %d, want 1", len(assignments))
	}
	if assignments[0].Column.Name != "age" {
		t.Fatalf("assignment column = %s, want age", assignments[0].Column.Name)
	}

	value, ok := assignments[0].Value.(clause.Expression)
	if !ok {
		t.Fatalf("assignment value %T does not implement clause.Expression", assignments[0].Value)
	}
	assertExpr(t, "assignment value", value, "`age` + ?", []any{1})
}
