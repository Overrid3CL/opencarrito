package home

import (
	"context"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

type Service struct{}

func NewService() *Service {
	return &Service{}
}

// Dashboard returns the minimal home dashboard: org name and today's date.
func (s *Service) Dashboard(_ context.Context, _ scope.Scope, orgName string) (DashboardDTO, error) {
	return DashboardDTO{
		OrgName:   orgName,
		TodayDate: time.Now().Format("2006-01-02"),
	}, nil
}
