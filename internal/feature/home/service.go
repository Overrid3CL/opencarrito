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

// Dashboard returns the minimal home dashboard: org name and client count,
// plus a flag to surface the "add your first client" onboarding hint.
func (s *Service) Dashboard(ctx context.Context, sc scope.Scope, orgName string) (DashboardDTO, error) {
	count, err := s.repo.ClientCount(ctx, sc.OrgID)
	if err != nil {
		return DashboardDTO{}, err
	}
	return DashboardDTO{
		OrgName:        orgName,
		TodayDate:      time.Now().Format("2006-01-02"),
		ClientCount:    count,
		ShowOnboarding: count == 0,
	}, nil
}
