package clause

import (
	"database/sql"

	"github.com/kiplagatcollins/fusion-orm/dialect/feature"
)

// Insert renders INSERT INTO table (columns).
type Insert struct {
	Table   string
	Columns []string
	// Output, when non-empty, renders SQL Server's
	// "OUTPUT INSERTED.<column>" between the column list and VALUES.
	Output string
}

// Name implements Interface.
func (Insert) Name() string { return "insert" }

// Build implements Interface.
func (i Insert) Build(b Builder) {
	// MySQL-style INSERT IGNORE is the DO NOTHING form of an upsert on
	// dialects without ON CONFLICT.
	if oc, ok := lookupClause(b, "on_conflict").(OnConflict); ok && oc.DoNothing &&
		!b.Dialector().Features().Has(feature.InsertOnConflict) &&
		b.Dialector().Features().Has(feature.InsertIgnore) {
		b.WriteString("INSERT IGNORE INTO ")
	} else {
		b.WriteString("INSERT INTO ")
	}
	b.WriteQuoted(i.Table)
	if len(i.Columns) > 0 {
		b.WriteString(" (")
		for n, col := range i.Columns {
			if n > 0 {
				b.WriteString(", ")
			}
			b.WriteQuoted(col)
		}
		b.AppendByte(')')
	}
	if i.Output != "" {
		b.WriteString(" OUTPUT INSERTED.")
		b.WriteQuoted(i.Output)
	}
}

// Values renders VALUES (...), (...).
type Values struct {
	Rows []Expression
}

// Name implements Interface.
func (Values) Name() string { return "values" }

// Build implements Interface.
func (v Values) Build(b Builder) {
	if len(v.Rows) == 0 {
		return
	}
	b.WriteString("VALUES ")
	for i := range v.Rows {
		if i > 0 {
			b.WriteString(", ")
		}
		b.AppendByte('(')
		v.Rows[i].Build(b)
		b.AppendByte(')')
	}
}

// Assignment is one SET pair.
type Assignment struct {
	Column string
	Value  Expression
}

// Set renders SET col = expr, ...
type Set struct {
	Assignments []Assignment
}

// Name implements Interface.
func (Set) Name() string { return "set" }

// Build implements Interface.
func (s Set) Build(b Builder) {
	if len(s.Assignments) == 0 {
		return
	}
	b.WriteString("SET ")
	for i, a := range s.Assignments {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteQuoted(a.Column)
		b.WriteString(" = ")
		a.Value.Build(b)
	}
}

// OnConflict renders ON CONFLICT (cols) DO NOTHING / DO UPDATE SET ...
type OnConflict struct {
	Columns       []string
	DoNothing     bool
	UpdateColumns []string
	// UpdateAll expands to every non-primary-key column of the model;
	// Statement.BuildClauses fills UpdateColumns and falls back to the
	// primary key as the conflict target.
	UpdateAll bool
}

// Name implements Interface.
func (OnConflict) Name() string { return "on_conflict" }

// Build implements Interface.
func (o OnConflict) Build(b Builder) {
	if !b.Dialector().Features().Has(feature.InsertOnConflict) {
		// MySQL-family upserts: DO NOTHING is rendered as INSERT IGNORE by
		// the Insert clause; DO UPDATE becomes ON DUPLICATE KEY UPDATE.
		if !b.Dialector().Features().Has(feature.InsertOnDuplicateKey) || o.DoNothing {
			return
		}
		if len(o.UpdateColumns) == 0 {
			return
		}
		b.WriteString("ON DUPLICATE KEY UPDATE ")
		for i, col := range o.UpdateColumns {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteQuoted(col)
			b.WriteString(" = VALUES(")
			b.WriteQuoted(col)
			b.AppendByte(')')
		}
		return
	}
	o.writeTarget(b)
	if o.DoNothing {
		b.WriteString(" DO NOTHING")
		return
	}
	if len(o.UpdateColumns) == 0 {
		// Nothing to update: skip the clause rather than emit invalid SQL
		// such as "ON CONFLICT ()" or a dangling "DO UPDATE SET"
		// (GORM #7346 empty-target class).
		return
	}
	b.WriteString(" DO UPDATE SET ")
	for i, col := range o.UpdateColumns {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteQuoted(col)
		b.WriteString(" = EXCLUDED.")
		b.WriteQuoted(col)
	}
}

// writeTarget renders "ON CONFLICT" plus the optional "(cols)" group — an
// empty target renders no parentheses, never "ON CONFLICT ()".
func (o OnConflict) writeTarget(b Builder) {
	b.WriteString("ON CONFLICT")
	if len(o.Columns) == 0 {
		return
	}
	b.WriteString(" (")
	for i, col := range o.Columns {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteQuoted(col)
	}
	b.WriteString(")")
}

// Returning renders RETURNING columns on dialects with the feature.
type Returning struct {
	Columns []string
	// Into, when non-nil, renders Oracle's "RETURNING cols INTO :n" form
	// and binds an output parameter that receives the generated value.
	Into any
}

// Name implements Interface.
func (Returning) Name() string { return "returning" }

// Build implements Interface.
func (r Returning) Build(b Builder) {
	if len(r.Columns) == 0 {
		return
	}
	if r.Into != nil {
		b.WriteString("RETURNING ")
		for i, col := range r.Columns {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteQuoted(col)
		}
		b.WriteString(" INTO ")
		b.AddVar(sql.Out{Dest: r.Into})
		return
	}
	if !b.Dialector().Features().Has(feature.Returning) {
		return
	}
	b.WriteString("RETURNING ")
	for i, col := range r.Columns {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteQuoted(col)
	}
}

// Update renders UPDATE table.
type Update struct {
	Table string
}

// Name implements Interface.
func (Update) Name() string { return "update" }

// Build implements Interface.
func (u Update) Build(b Builder) {
	b.WriteString("UPDATE ")
	b.WriteQuoted(u.Table)
}

// Delete renders DELETE FROM table.
type Delete struct {
	Table string
}

// Name implements Interface.
func (Delete) Name() string { return "delete" }

// Build implements Interface.
func (d Delete) Build(b Builder) {
	b.WriteString("DELETE FROM ")
	b.WriteQuoted(d.Table)
}
