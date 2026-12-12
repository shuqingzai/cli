package field_test

import (
	"fmt"
	"strings"
	"testing"

	"gorm.io/gorm/clause"
)

// exprRenderer is a deterministic clause.Builder with MySQL-style quoting.
// Quoting is a dialect concern owned by gorm; the fake isolates the field
// package's own behavior: which operator, which operands, which bind values.
type exprRenderer struct {
	sb   strings.Builder
	vars []any
}

func (r *exprRenderer) WriteByte(c byte) error {
	r.sb.WriteByte(c)
	return nil
}

func (r *exprRenderer) WriteString(s string) (int, error) {
	return r.sb.WriteString(s)
}

func (r *exprRenderer) AddError(err error) error {
	return err
}

func (r *exprRenderer) WriteQuoted(f any) {
	switch v := f.(type) {
	case clause.Column:
		if v.Table != "" {
			_, _ = r.WriteString("`" + v.Table + "`.")
		}
		_, _ = r.WriteString("`" + v.Name + "`")
	case clause.Table:
		_, _ = r.WriteString("`" + v.Name + "`")
	default:
		_, _ = r.WriteString("`" + fmt.Sprint(f) + "`")
	}
}

func (r *exprRenderer) AddVar(_ clause.Writer, vars ...any) {
	// Mirrors gorm's real AddVar (statement.go): comma between values.
	for idx, v := range vars {
		if idx > 0 {
			_ = r.WriteByte(',')
		}
		switch tv := v.(type) {
		case clause.Column, clause.Table:
			r.WriteQuoted(tv)
		case clause.Expression:
			tv.Build(r)
		default:
			r.vars = append(r.vars, tv)
			_, _ = r.WriteString("?")
		}
	}
}

// renderExpr builds expr and returns the rendered SQL fragment and bind values.
func renderExpr(t *testing.T, expr clause.Expression) (sql string, vars []any) {
	t.Helper()
	r := &exprRenderer{}
	expr.Build(r)
	return r.sb.String(), r.vars
}

// renderSQL builds expr and returns only the rendered SQL fragment.
func renderSQL(t *testing.T, expr clause.Expression) string {
	t.Helper()
	sql, _ := renderExpr(t, expr)
	return sql
}
