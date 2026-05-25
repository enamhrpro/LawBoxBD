package repository

import (
	"fmt"
	"strings"
)

// queryBuilder assembles parameterised WHERE clauses.
// Each "?" in a condition string is replaced left-to-right with $N.
type queryBuilder struct {
	wheres []string
	args   []interface{}
}

func (qb *queryBuilder) Add(condition string, vals ...interface{}) {
	cond := condition
	for _, v := range vals {
		idx := len(qb.args) + 1
		cond = strings.Replace(cond, "?", fmt.Sprintf("$%d", idx), 1)
		qb.args = append(qb.args, v)
	}
	qb.wheres = append(qb.wheres, cond)
}

func (qb *queryBuilder) Where() string {
	if len(qb.wheres) == 0 {
		return ""
	}
	return "WHERE " + strings.Join(qb.wheres, " AND ")
}

func (qb *queryBuilder) Args() []interface{}  { return qb.args }
func (qb *queryBuilder) NextIdx() int          { return len(qb.args) + 1 }
func (qb *queryBuilder) AppendArgs(vals ...interface{}) []interface{} {
	return append(qb.args, vals...)
}
