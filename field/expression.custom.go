package field

import "gorm.io/gorm/clause"

// Build renders the field as a quoted column reference, so Field[T]
// satisfies clause.Expression. Every *Expr method then accepts fields as
// operands, e.g. field1.EqExpr(field2) generates "field1 = field2".
func (f Field[T]) Build(builder clause.Builder) {
	builder.WriteQuoted(f.column)
}

// Build renders the field as a quoted column reference, so Number[T]
// satisfies clause.Expression.
func (n Number[T]) Build(builder clause.Builder) {
	builder.WriteQuoted(n.column)
}

// Build renders the field as a quoted column reference, so String
// satisfies clause.Expression.
func (s String) Build(builder clause.Builder) {
	builder.WriteQuoted(s.column)
}

// Build renders the field as a quoted column reference, so Bool
// satisfies clause.Expression.
func (b Bool) Build(builder clause.Builder) {
	builder.WriteQuoted(b.column)
}

// Build renders the field as a quoted column reference, so Time
// satisfies clause.Expression.
func (t Time) Build(builder clause.Builder) {
	builder.WriteQuoted(t.column)
}

// Build renders the field as a quoted column reference, so Bytes
// satisfies clause.Expression.
func (b Bytes) Build(builder clause.Builder) {
	builder.WriteQuoted(b.column)
}
