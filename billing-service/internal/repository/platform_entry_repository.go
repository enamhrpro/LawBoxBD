package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"billing-service/internal/db"
	"billing-service/internal/model"

	"github.com/google/uuid"
)

var ErrPlatformEntryNotFound = errors.New("platform entry not found")

type PlatformEntryRepository interface {
	Create(ctx context.Context, req *model.CreatePlatformEntryRequest, userID string) (*model.PlatformEntry, error)
	FindByID(ctx context.Context, id string) (*model.PlatformEntry, error)
	List(ctx context.Context, f *model.PlatformEntryFilter) ([]*model.PlatformEntry, int, error)
	Update(ctx context.Context, id string, req *model.UpdatePlatformEntryRequest) (*model.PlatformEntry, error)
	Delete(ctx context.Context, id string) error
	Summary(ctx context.Context, dateFrom, dateTo string) (*model.PlatformSummary, error)
	Statement(ctx context.Context, dateFrom, dateTo, groupBy string) ([]*model.StatementLine, error)
}

type platformEntryRepository struct{ q db.Querier }

func NewPlatformEntryRepository(q db.Querier) PlatformEntryRepository {
	return &platformEntryRepository{q: q}
}

const entryCols = `id, type, category, amount, description, reference, entry_date, created_by, created_at, updated_at`

func scanEntry(row interface {
	Scan(...interface{}) error
}) (*model.PlatformEntry, error) {
	var e model.PlatformEntry
	return &e, row.Scan(
		&e.ID, &e.Type, &e.Category, &e.Amount, &e.Description,
		&e.Reference, &e.EntryDate, &e.CreatedBy, &e.CreatedAt, &e.UpdatedAt,
	)
}

func (r *platformEntryRepository) Create(ctx context.Context, req *model.CreatePlatformEntryRequest, userID string) (*model.PlatformEntry, error) {
	entryDate, err := time.Parse("2006-01-02", req.EntryDate)
	if err != nil {
		return nil, fmt.Errorf("invalid entry_date: %w", err)
	}
	e := &model.PlatformEntry{
		ID:          uuid.NewString(),
		Type:        req.Type,
		Category:    req.Category,
		Amount:      req.Amount,
		Description: req.Description,
		Reference:   req.Reference,
		EntryDate:   entryDate,
		CreatedBy:   userID,
	}
	const q = `INSERT INTO platform_entries
		(id, type, category, amount, description, reference, entry_date, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING ` + entryCols
	return scanEntry(r.q.QueryRowContext(ctx, q,
		e.ID, e.Type, e.Category, e.Amount, e.Description, e.Reference, e.EntryDate, e.CreatedBy,
	))
}

func (r *platformEntryRepository) FindByID(ctx context.Context, id string) (*model.PlatformEntry, error) {
	row := r.q.QueryRowContext(ctx, `SELECT `+entryCols+` FROM platform_entries WHERE id=$1`, id)
	e, err := scanEntry(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrPlatformEntryNotFound
	}
	return e, err
}

func (r *platformEntryRepository) List(ctx context.Context, f *model.PlatformEntryFilter) ([]*model.PlatformEntry, int, error) {
	var wheres []string
	var args []interface{}
	n := 1

	if f.Type != "" {
		wheres = append(wheres, fmt.Sprintf("type=$%d", n))
		args = append(args, f.Type); n++
	}
	if f.Category != "" {
		wheres = append(wheres, fmt.Sprintf("category ILIKE $%d", n))
		args = append(args, "%"+f.Category+"%"); n++
	}
	if f.DateFrom != "" {
		wheres = append(wheres, fmt.Sprintf("entry_date>=$%d", n))
		args = append(args, f.DateFrom); n++
	}
	if f.DateTo != "" {
		wheres = append(wheres, fmt.Sprintf("entry_date<=$%d", n))
		args = append(args, f.DateTo); n++
	}

	where := ""
	if len(wheres) > 0 {
		where = " WHERE " + strings.Join(wheres, " AND ")
	}

	var total int
	if err := r.q.QueryRowContext(ctx, `SELECT COUNT(*) FROM platform_entries`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	if f.Page < 1 { f.Page = 1 }
	if f.Limit < 1 { f.Limit = 20 }
	offset := (f.Page - 1) * f.Limit
	args = append(args, f.Limit, offset)

	rows, err := r.q.QueryContext(ctx,
		`SELECT `+entryCols+` FROM platform_entries`+where+
			fmt.Sprintf(` ORDER BY entry_date DESC LIMIT $%d OFFSET $%d`, n, n+1),
		args...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []*model.PlatformEntry
	for rows.Next() {
		e, err := scanEntry(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, e)
	}
	return list, total, rows.Err()
}

func (r *platformEntryRepository) Update(ctx context.Context, id string, req *model.UpdatePlatformEntryRequest) (*model.PlatformEntry, error) {
	var sets []string
	var args []interface{}
	n := 1

	if req.Type != "" {
		sets = append(sets, fmt.Sprintf("type=$%d", n)); args = append(args, req.Type); n++
	}
	if req.Category != "" {
		sets = append(sets, fmt.Sprintf("category=$%d", n)); args = append(args, req.Category); n++
	}
	if req.Amount > 0 {
		sets = append(sets, fmt.Sprintf("amount=$%d", n)); args = append(args, req.Amount); n++
	}
	sets = append(sets, fmt.Sprintf("description=$%d", n)); args = append(args, req.Description); n++
	sets = append(sets, fmt.Sprintf("reference=$%d", n)); args = append(args, req.Reference); n++
	if req.EntryDate != "" {
		t, err := time.Parse("2006-01-02", req.EntryDate)
		if err == nil {
			sets = append(sets, fmt.Sprintf("entry_date=$%d", n)); args = append(args, t); n++
		}
	}

	if len(sets) == 0 {
		return r.FindByID(ctx, id)
	}
	args = append(args, id)
	q := `UPDATE platform_entries SET ` + strings.Join(sets, ",") +
		fmt.Sprintf(` WHERE id=$%d RETURNING `+entryCols, n)
	e, err := scanEntry(r.q.QueryRowContext(ctx, q, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrPlatformEntryNotFound
	}
	return e, err
}

func (r *platformEntryRepository) Delete(ctx context.Context, id string) error {
	res, err := r.q.ExecContext(ctx, `DELETE FROM platform_entries WHERE id=$1`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrPlatformEntryNotFound
	}
	return nil
}

func (r *platformEntryRepository) Summary(ctx context.Context, dateFrom, dateTo string) (*model.PlatformSummary, error) {
	var wheres []string
	var args []interface{}
	n := 1
	if dateFrom != "" {
		wheres = append(wheres, fmt.Sprintf("entry_date>=$%d", n)); args = append(args, dateFrom); n++
	}
	if dateTo != "" {
		wheres = append(wheres, fmt.Sprintf("entry_date<=$%d", n)); args = append(args, dateTo); n++
	}
	where := ""
	if len(wheres) > 0 {
		where = " WHERE " + strings.Join(wheres, " AND ")
	}

	rows, err := r.q.QueryContext(ctx,
		`SELECT type, COALESCE(SUM(amount),0) FROM platform_entries`+where+` GROUP BY type`,
		args...,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	s := &model.PlatformSummary{}
	for rows.Next() {
		var t string
		var amt float64
		if err := rows.Scan(&t, &amt); err != nil {
			return nil, err
		}
		switch model.EntryType(t) {
		case model.EntryIncome:
			s.TotalIncome = amt
		case model.EntryExpense:
			s.TotalExpense = amt
		case model.EntryDeposit:
			s.TotalDeposit = amt
		case model.EntryReceivable:
			s.TotalReceivable = amt
		case model.EntryPayable:
			s.TotalPayable = amt
		}
	}
	s.GrossProfit = s.TotalIncome - s.TotalExpense
	s.NetIncome = s.TotalIncome + s.TotalDeposit - s.TotalExpense - s.TotalPayable
	return s, rows.Err()
}

func (r *platformEntryRepository) Statement(ctx context.Context, dateFrom, dateTo, groupBy string) ([]*model.StatementLine, error) {
	var truncUnit string
	switch groupBy {
	case "yearly":
		truncUnit = "year"
	case "quarterly":
		truncUnit = "quarter"
	default:
		truncUnit = "month"
	}

	var wheres []string
	var args []interface{}
	n := 1
	if dateFrom != "" {
		wheres = append(wheres, fmt.Sprintf("entry_date>=$%d", n)); args = append(args, dateFrom); n++
	}
	if dateTo != "" {
		wheres = append(wheres, fmt.Sprintf("entry_date<=$%d", n)); args = append(args, dateTo); n++
	}
	where := ""
	if len(wheres) > 0 {
		where = " WHERE " + strings.Join(wheres, " AND ")
	}

	q := fmt.Sprintf(`
		SELECT
			DATE_TRUNC('%s', entry_date)  AS period,
			COALESCE(SUM(CASE WHEN type='income'     THEN amount ELSE 0 END), 0) AS income,
			COALESCE(SUM(CASE WHEN type='expense'    THEN amount ELSE 0 END), 0) AS expense,
			COALESCE(SUM(CASE WHEN type='deposit'    THEN amount ELSE 0 END), 0) AS deposit
		FROM platform_entries
		%s
		GROUP BY period
		ORDER BY period
	`, truncUnit, where)

	rows, err := r.q.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lines []*model.StatementLine
	for rows.Next() {
		var periodTime time.Time
		var income, expense, deposit float64
		if err := rows.Scan(&periodTime, &income, &expense, &deposit); err != nil {
			return nil, err
		}
		label := formatPeriod(periodTime, truncUnit)
		lines = append(lines, &model.StatementLine{
			Period:    label,
			Income:    income,
			Expense:   expense,
			Deposit:   deposit,
			NetIncome: income + deposit - expense,
		})
	}
	return lines, rows.Err()
}

func formatPeriod(t time.Time, unit string) string {
	switch unit {
	case "year":
		return fmt.Sprintf("%d", t.Year())
	case "quarter":
		q := (int(t.Month())-1)/3 + 1
		return fmt.Sprintf("%d-Q%d", t.Year(), q)
	default:
		return t.Format("2006-01")
	}
}
