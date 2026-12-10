package organization

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
)

func TestRoleSlugFromName(t *testing.T) {
	cases := map[string]string{
		"Jefe de Taller Mecánico": "jefe-de-taller-mecanico",
		"  Ñandú  Técnico! ":      "nandu-tecnico",
		"Ventas/Soporte":          "ventas-soporte",
		"!!!":                     "",
		"A":                       "a",
	}
	for in, want := range cases {
		if got := roleSlugFromName(in); got != want {
			t.Errorf("roleSlugFromName(%q) = %q, want %q", in, got, want)
		}
	}
	long := roleSlugFromName(strings.Repeat("abc ", 30))
	if len(long) > maxRoleSlugLen || strings.HasSuffix(long, "-") {
		t.Errorf("slug too long or dangling dash: %q", long)
	}
}

func TestRoleSlugValidationAndReserved(t *testing.T) {
	for _, ok := range []string{"a", "jefe-de-ventas", "rol-2"} {
		if !validRoleSlug(ok) {
			t.Errorf("%q must be valid", ok)
		}
	}
	for _, bad := range []string{"", "-a", "a-", "a--b", "A b", strings.Repeat("a", maxRoleSlugLen+1)} {
		if validRoleSlug(bad) {
			t.Errorf("%q must be invalid", bad)
		}
	}
	for _, r := range []string{"owner", " Admin ", "MEMBER"} {
		if !isReservedRoleSlug(r) {
			t.Errorf("%q must be reserved", r)
		}
	}
	if isReservedRoleSlug("jefe") {
		t.Error("jefe is not reserved")
	}
}

func TestSystemSlugForBase(t *testing.T) {
	if systemSlugForBase("owner") != SlugOwner || systemSlugForBase("admin") != SlugAdmin ||
		systemSlugForBase("member") != SlugMember || systemSlugForBase("x") != SlugMember {
		t.Fatal("unexpected mapping")
	}
}

func TestSanitizeRoleKeys(t *testing.T) {
	got, err := sanitizeRoleKeys([]string{" store.manage ", "catalog.view", "store.manage", ""})
	if err != nil || !reflect.DeepEqual(got, []string{"catalog.view", "store.manage"}) {
		t.Fatalf("got %v err=%v", got, err)
	}
	if _, err := sanitizeRoleKeys([]string{"nope.nope"}); err != ErrUnknownPermission {
		t.Fatalf("unknown key: %v", err)
	}
	if _, err := sanitizeRoleKeys([]string{PermDeleteOrg}); err != ErrOwnerOnlyPermission {
		t.Fatalf("owner-only key: %v", err)
	}
}

func TestRequireCovers(t *testing.T) {
	admin := orgctx.OrgMember{Role: "admin", Perms: permission.NewSet("store.manage")}
	if err := requireCovers(admin, permission.NewSet("store.manage")); err != nil {
		t.Fatalf("subset must pass: %v", err)
	}
	if err := requireCovers(admin, permission.NewSet("store.manage", "payment.manage")); err != ErrPrivilegeEscalation {
		t.Fatalf("superset must fail: %v", err)
	}
	owner := orgctx.OrgMember{Role: "owner"}
	if err := requireCovers(owner, permission.AllKnown()); err != nil {
		t.Fatalf("owner may grant anything: %v", err)
	}
}

func TestCanGrantBase(t *testing.T) {
	member := orgctx.OrgMember{Role: "member"}
	admin := orgctx.OrgMember{Role: "admin"}
	if !canGrantBase(member, "member") || canGrantBase(member, "admin") || !canGrantBase(admin, "admin") {
		t.Fatal("only owner/admin hand out admin-based roles")
	}
}

func TestFormListAndFieldNames(t *testing.T) {
	// El front envía estos nombres; si cambian, página y handler dejan de hablar.
	if FieldRoleName != "name" || FieldRoleDescription != "description" || FieldRoleBase != "base_role" ||
		FieldRoleCopyFrom != "copy_from_role_id" || FieldRolePermissions != "permissions" ||
		FieldRoleReassignTo != "reassign_to_role_id" {
		t.Fatal("role form field names changed")
	}
	form := url.Values{"permissions": {"a", "b"}, "permissions[]": {"c"}}
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if got := formList(req, "permissions"); !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Fatalf("got %v", got)
	}
}

func TestLabelMemberRoles(t *testing.T) {
	members := []MemberDTO{{RoleID: "r1", Role: "member"}, {Role: "admin"}, {Role: "owner"}, {Role: "member"}}
	invs := []InvitationDTO{{RoleID: "r1", Role: "member"}, {Role: "admin"}}
	labelMemberRoles(members, invs, []RoleDTO{{ID: "r1", Name: "Vendedor"}})
	want := []string{"Vendedor", "Administrador", "Propietario", "Miembro"}
	for i, w := range want {
		if members[i].RoleName != w {
			t.Errorf("member %d: %q, want %q", i, members[i].RoleName, w)
		}
	}
	if invs[0].RoleName != "Vendedor" || invs[1].RoleName != "Administrador" {
		t.Errorf("invitations: %+v", invs)
	}
}

func TestRolesUnavailableWithoutRepository(t *testing.T) {
	svc := &Service{}
	if svc.RolesEnabled() {
		t.Fatal("roles must be disabled without a repository")
	}
	actor := orgctx.OrgMember{OrgID: "o", Role: "owner"}
	if _, err := svc.CreateRole(context.Background(), actor, CreateRoleInput{Name: "x"}); err != errRolesUnavailable {
		t.Fatalf("want errRolesUnavailable, got %v", err)
	}
	// Sin repositorio de roles el servicio sigue mostrando la membresía legacy.
	if err := svc.AssignMemberRole(context.Background(), actor, "u", "r"); err != errRolesUnavailable {
		t.Fatalf("assign: %v", err)
	}
}
