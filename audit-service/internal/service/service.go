package service

import (
	"context"

	"go.uber.org/zap"
	"audit-service/internal/model"
	"audit-service/internal/repository"
)

type Service struct {
	repo *repository.Repository
	log  *zap.Logger
}

func New(repo *repository.Repository, log *zap.Logger) *Service {
	return &Service{repo: repo, log: log}
}

func (s *Service) LogAudit(ctx context.Context, req *model.LogAuditRequest) (*model.AuditEntry, error) {
	entry, err := s.repo.LogAudit(ctx, req)
	if err != nil {
		s.log.Error("audit log write failed", zap.Error(err), zap.String("action", req.Action))
		return nil, err
	}
	return entry, nil
}

func (s *Service) QueryAudit(ctx context.Context, req *model.AuditQueryRequest) (*model.AuditQueryResponse, error) {
	entries, total, err := s.repo.QueryAudit(ctx, req)
	if err != nil {
		return nil, err
	}
	return &model.AuditQueryResponse{
		Entries:  entries,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

func (s *Service) LogSecurityEvent(ctx context.Context, req *model.LogSecurityEventRequest) (*model.SecurityEvent, error) {
	ev, err := s.repo.LogSecurityEvent(ctx, req)
	if err != nil {
		s.log.Error("security event log failed", zap.Error(err))
		return nil, err
	}
	s.log.Warn("security event",
		zap.String("class", req.EventClass),
		zap.String("severity", req.Severity),
		zap.Stringp("actor", req.ActorID),
	)
	return ev, nil
}
