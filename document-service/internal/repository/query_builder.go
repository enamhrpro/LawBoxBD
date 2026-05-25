package repository

import (
	"fmt"
	"strings"
)

type queryBuilder struct {
	wheres []string
	args   []interface{}
}

func (qb *queryBuilder) Add(condition string, vals ...interface{}) {
	cond := condition
	for _, val := range vals {
		idx := len(qb.args) + 1
		cond = strings.Replace(cond, "?", fmt.Sprintf("$%d", idx), 1)
		qb.args = append(qb.args, val)
	}
	qb.wheres = append(qb.wheres, cond)
}

func (qb *queryBuilder) Where() string {
	if len(qb.wheres) == 0 {
		return ""
	}
	return "WHERE " + strings.Join(qb.wheres, " AND ")
}

func (qb *queryBuilder) Args() []interface{} {
	return qb.args
}

func (qb *queryBuilder) NextIdx() int {
	return len(qb.args) + 1
}
