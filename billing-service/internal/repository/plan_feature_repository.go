package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"billing-service/internal/db"
	"billing-service/internal/model"
)

var ErrPlanFeatureNotFound = errors.New("plan feature not found")

type PlanFeatureRepository interface {
	FindAll(ctx context.Context) ([]*model.PlanFeature, error)
	FindByPlan(ctx context.Context, plan string) (*model.PlanFeature, error)
	Update(ctx context.Context, plan string, req *model.UpdatePlanFeatureRequest) (*model.PlanFeature, error)
}

type planFeatureRepository struct{ q db.Querier }

func NewPlanFeatureRepository(q db.Querier) PlanFeatureRepository {
	return &planFeatureRepository{q: q}
}

const planFeatureCols = `id, plan, max_users, max_cases, ai_messages_per_month, documents_per_month,
	ai_enabled, billing_enabled, documents_enabled, advanced_reports, api_access, priority_support,
	created_at, updated_at`

func scanPlanFeature(row interface{ Scan(...interface{}) error }) (*model.PlanFeature, error) {
	var f model.PlanFeature
	return &f, row.Scan(
		&f.ID, &f.Plan, &f.MaxUsers, &f.MaxCases, &f.AIMessagesPerMonth, &f.DocumentsPerMonth,
		&f.AIEnabled, &f.BillingEnabled, &f.DocumentsEnabled, &f.AdvancedReports,
		&f.APIAccess, &f.PrioritySupport, &f.CreatedAt, &f.UpdatedAt,
	)
}

func (r *planFeatureRepository) FindAll(ctx context.Context) ([]*model.PlanFeature, error) {
	rows, err := r.q.QueryContext(ctx,
		`SELECT `+planFeatureCols+` FROM plan_features ORDER BY
		  CASE plan WHEN 'starter' THEN 1 WHEN 'pro' THEN 2 WHEN 'enterprise' THEN 3 ELSE 4 END`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*model.PlanFeature
	for rows.Next() {
		f, err := scanPlanFeature(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, f)
	}
	return list, rows.Err()
}

func (r *planFeatureRepository) FindByPlan(ctx context.Context, plan string) (*model.PlanFeature, error) {
	row := r.q.QueryRowContext(ctx,
		`SELECT `+planFeatureCols+` FROM plan_features WHERE plan=$1`, plan,
	)
	f, err := scanPlanFeature(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrPlanFeatureNotFound
	}
	return f, err
}

func (r *planFeatureRepository) Update(ctx context.Context, plan string, req *model.UpdatePlanFeatureRequest) (*model.PlanFeature, error) {
	var sets []string
	var args []interface{}
	n := 1

	if req.MaxUsers != nil {
		sets = append(sets, fmt.Sprintf("max_users=$%d", n)); args = append(args, *req.MaxUsers); n++
	}
	if req.MaxCases != nil {
		sets = append(sets, fmt.Sprintf("max_cases=$%d", n)); args = append(args, *req.MaxCases); n++
	}
	if req.AIMessagesPerMonth != nil {
		sets = append(sets, fmt.Sprintf("ai_messages_per_month=$%d", n)); args = append(args, *req.AIMessagesPerMonth); n++
	}
	if req.DocumentsPerMonth != nil {
		sets = append(sets, fmt.Sprintf("documents_per_month=$%d", n)); args = append(args, *req.DocumentsPerMonth); n++
	}
	if req.AIEnabled != nil {
		sets = append(sets, fmt.Sprintf("ai_enabled=$%d", n)); args = append(args, *req.AIEnabled); n++
	}
	if req.BillingEnabled != nil {
		sets = append(sets, fmt.Sprintf("billing_enabled=$%d", n)); args = append(args, *req.BillingEnabled); n++
	}
	if req.DocumentsEnabled != nil {
		sets = append(sets, fmt.Sprintf("documents_enabled=$%d", n)); args = append(args, *req.DocumentsEnabled); n++
	}
	if req.AdvancedReports != nil {
		sets = append(sets, fmt.Sprintf("advanced_reports=$%d", n)); args = append(args, *req.AdvancedReports); n++
	}
	if req.APIAccess != nil {
		sets = append(sets, fmt.Sprintf("api_access=$%d", n)); args = append(args, *req.APIAccess); n++
	}
	if req.PrioritySupport != nil {
		sets = append(sets, fmt.Sprintf("priority_support=$%d", n)); args = append(args, *req.PrioritySupport); n++
	}

	if len(sets) == 0 {
		return r.FindByPlan(ctx, plan)
	}

	args = append(args, plan)
	q := `UPDATE plan_features SET ` + strings.Join(sets, ",") +
		fmt.Sprintf(` WHERE plan=$%d RETURNING `+planFeatureCols, n)

	f, err := scanPlanFeature(r.q.QueryRowContext(ctx, q, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrPlanFeatureNotFound
	}
	return f, err
}
