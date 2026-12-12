package field

import (
	"testing"

	"gorm.io/gorm/clause"
)

// simpleColumnString is the shared implementation behind SimpleColumn; its
// branch matrix (table qualifier, CurrentTable omission, primary key, alias)
// is only constructible from inside the package, so the matrix lives in this
// internal test. The public methods are exercised below for every type.
func TestSimpleColumn_branches(t *testing.T) {
	tests := []struct {
		name   string
		column clause.Column
		want   string
	}{
		{
			name:   "name only",
			column: clause.Column{Name: "age"},
			want:   "age",
		},
		{
			name:   "table qualified",
			column: clause.Column{Table: "users", Name: "age"},
			want:   "users.age",
		},
		{
			name:   "current table omitted",
			column: clause.Column{Table: clause.CurrentTable, Name: "age"},
			want:   "age",
		},
		{
			name:   "primary key",
			column: clause.Column{Name: clause.PrimaryKey},
			want:   "id",
		},
		{
			name:   "alias",
			column: clause.Column{Name: "age", Alias: "user_age"},
			want:   "age AS user_age",
		},
		{
			name:   "table qualified with alias",
			column: clause.Column{Table: "users", Name: "age", Alias: "user_age"},
			want:   "users.age AS user_age",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := Field[int]{column: tt.column}
			if got := f.SimpleColumn(); got != tt.want {
				t.Fatalf("SimpleColumn() = %s, want %s", got, tt.want)
			}
		})
	}
}

// Every exported field type delegates to the shared helper.
func TestSimpleColumn_delegation(t *testing.T) {
	col := clause.Column{Table: "users", Name: "age"}

	tests := []struct {
		name string
		got  string
	}{
		{"Number[T]", Number[int]{column: col}.SimpleColumn()},
		{"String", String{column: col}.SimpleColumn()},
		{"Bool", Bool{column: col}.SimpleColumn()},
		{"Time", Time{column: col}.SimpleColumn()},
		{"Bytes", Bytes{column: col}.SimpleColumn()},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := (Field[int]{column: col}).SimpleColumn()
			if tt.got != want {
				t.Fatalf("SimpleColumn() = %s, want %s", tt.got, want)
			}
		})
	}
}
