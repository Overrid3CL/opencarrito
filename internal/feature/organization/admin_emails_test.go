package organization

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

type adminEmailsRepo struct {
	Repository
	members []Member
	err     error
}

func (r adminEmailsRepo) ListMembers(context.Context, string) ([]Member, error) {
	return r.members, r.err
}

func TestAdminEmails_OwnersAndAdminsOnly(t *testing.T) {
	svc := NewService(adminEmailsRepo{members: []Member{
		{Email: "owner@x.cl", Role: "owner"},
		{Email: "member@x.cl", Role: "member"},
		{Email: "admin@x.cl", Role: "admin"},
		{Email: "OWNER@x.cl", Role: "admin"}, // duplicate, case-insensitive
		{Email: "", Role: "admin"},           // no email
	}}, config.Config{}, nil)
	got, err := svc.AdminEmails(context.Background(), "org-1")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"owner@x.cl", "admin@x.cl"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestAdminEmails_PropagatesError(t *testing.T) {
	svc := NewService(adminEmailsRepo{err: errors.New("boom")}, config.Config{}, nil)
	if _, err := svc.AdminEmails(context.Background(), "org-1"); err == nil {
		t.Fatal("expected error")
	}
}
