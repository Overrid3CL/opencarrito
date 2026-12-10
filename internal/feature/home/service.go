package home

import (
	"context"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// Dashboard returns the minimal home dashboard: org name and today's date.
func (s *Service) Dashboard(ctx context.Context, sc scope.Scope, orgName string) (DashboardDTO, error) {
	_ = ctx
	_ = sc
	_ = s.repo
	return DashboardDTO{
		OrgName:   orgName,
		TodayDate: time.Now().Format("2006-01-02"),
	}, nil
}
