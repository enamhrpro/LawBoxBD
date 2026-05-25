package repository

import (
	"fmt"
	"strings"
)

// queryBuilder assembles a parameterised WHERE clause incrementally.
// Use "?" as a single-arg placeholder inside the condition string; multiple
// "?" in one condition string are replaced left-to-right.
//
// Example:
//
//	qb := &queryBuilder{}
//	qb.Add("status = ?", "active")
//	qb.Add("(title ILIKE ? OR case_number ILIKE ?)", "%foo%", "%foo%")
//	// WHERE status = $1 AND (title ILIKE $2 OR case_number ILIKE $3)
type queryBuilder struct {
	wheres []string
	args   []interface{}
}

// Add appends one WHERE condition with its bound values.
func (qb *queryBuilder) Add(condition string, vals ...interface{}) {
	cond := condition
	for _, val := range vals {
		idx := len(qb.args) + 1
		cond = strings.Replace(cond, "?", fmt.Sprintf("$%d", idx), 1)
		qb.args = append(qb.args, val)
	}
	qb.wheres = append(qb.wheres, cond)
}

// Where returns the full "WHERE …" clause, or "" if no conditions were added.
func (qb *queryBuilder) Where() string {
	if len(qb.wheres) == 0 {
		return ""
	}
	return "WHERE " + strings.Join(qb.wheres, " AND ")
}

// Args returns the collected bound values.
func (qb *queryBuilder) Args() []interface{} { return qb.args }

// NextIdx returns the $N index that the next added arg will receive.
func (qb *queryBuilder) NextIdx() int { return len(qb.args) + 1 }

// AppendArgs appends extra values (e.g. LIMIT / OFFSET) and returns the
// complete slice ready to pass to QueryContext.
func (qb *queryBuilder) AppendArgs(vals ...interface{}) []interface{} {
	return append(qb.args, vals...)
}
