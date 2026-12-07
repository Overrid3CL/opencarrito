package client_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/assistant"
	"github.com/Overrid3CL/opencarrito/internal/feature/client"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/google/uuid"
)

var _ assistant.ContextSource = (*client.AssistantSource)(nil)

func flatten(c assistant.Context) string {
	var b strings.Builder
	for _, s := range c.Sections {
		b.WriteString(s.Heading + "\n")
		for _, l := range s.Lines {
			b.WriteString(l + "\n")
		}
	}
	return b.String()
}

func TestAssistantSource_UseCase(t *testing.T) {
	if got := client.NewAssistantSource(nil).UseCase(); got != assistant.UseCaseClientSummary {
		t.Fatalf("use case = %q", got)
	}
}

// El contexto minimiza datos (sin RUT, teléfono ni correo) y respeta la
// redacción de notas internas según el permiso de quien genera.
func TestAssistantSource_ContextRedactsInternalNotesAndMinimizesData(t *testing.T) {
	f := setupTwoOrgs(t)
	svc := client.NewService(f.repo, client.ServiceOptions{})
	src := client.NewAssistantSource(svc)

	tag := uuid.NewString()[:8]
	adminCtx := ctxFor(context.Background(), f.a, orgctx.RoleAdmin)
	created, err := svc.Create(adminCtx, client.BundleInput{
		ClientType: client.ClientTypeEmpresa, Name: "Ferretería " + tag, LegalName: "Ferretería " + tag + " SpA",
		TaxID: "76.086.428-5", PrimaryContactName: "Marta Rojas", PrimaryContactRole: "Gerente",
		PrimaryContactEmail: "marta-" + tag + "@test.local", PrimaryContactPhone: "+56911112222",
		InternalNotes: "NOTA-INTERNA-CLIENTE", CustomData: "{}",
		PrimaryAddress: client.Address{Street1: "Av. Siempre Viva 742", City: "Santiago", Country: "CL"},
		Locations: []client.LocationInput{{
			Name: "Bodega Norte", AccessNotes: "Entrar por portón 2", InternalNotes: "NOTA-INTERNA-SEDE",
			ServiceAddress: client.Address{Street1: "Camino 1", City: "Quilicura", Country: "CL"}, BillingSameAsService: true, CustomData: "{}",
		}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	id := created.Client.ID

	withNotes, err := src.Context(adminCtx, id)
	if err != nil {
		t.Fatal(err)
	}
	text := flatten(withNotes)
	for _, want := range []string{"Ferretería " + tag, "Razón social", "Marta Rojas (Gerente)", "Av. Siempre Viva 742", "Bodega Norte", "Quilicura", "Entrar por portón 2", "NOTA-INTERNA-CLIENTE", "NOTA-INTERNA-SEDE"} {
		if !strings.Contains(text, want) {
			t.Errorf("admin context missing %q:\n%s", want, text)
		}
	}
	for _, banned := range []string{"76.086.428-5", "76086428", "+56911112222", "marta-" + tag} {
		if strings.Contains(text, banned) {
			t.Errorf("context must not carry %q:\n%s", banned, text)
		}
	}

	// Un miembro sin client.view_internal_notes no hace llegar notas al modelo.
	memberCtx := ctxFor(context.Background(), f.a, orgctx.RoleMember)
	redacted, err := src.Context(memberCtx, id)
	if err != nil {
		t.Fatal(err)
	}
	rtext := flatten(redacted)
	if strings.Contains(rtext, "NOTA-INTERNA") {
		t.Fatalf("internal notes leaked to a member:\n%s", rtext)
	}
	if !strings.Contains(rtext, "Entrar por portón 2") || !strings.Contains(rtext, "Bodega Norte") {
		t.Errorf("non-internal data must still be present:\n%s", rtext)
	}
}

func TestAssistantSource_IsolatedBetweenOrganizations(t *testing.T) {
	f := setupTwoOrgs(t)
	src := client.NewAssistantSource(client.NewService(f.repo, client.ServiceOptions{}))

	// Un usuario de A no puede armar contexto con un cliente de B.
	ctxA := ctxFor(context.Background(), f.a, orgctx.RoleOwner)
	_, err := src.Context(ctxA, f.bClient.Client.ID)
	if !errors.Is(err, assistant.ErrNotFound) {
		t.Fatalf("cross-org context: err=%v, want assistant.ErrNotFound", err)
	}
	// El dueño legítimo sí.
	ctxB := ctxFor(context.Background(), f.b, orgctx.RoleOwner)
	c, err := src.Context(ctxB, f.bClient.Client.ID)
	if err != nil || !strings.Contains(flatten(c), f.bClient.Client.Name) {
		t.Fatalf("own org context: %v", err)
	}
	f.assertBUntouched(t)
}

func TestAssistantSource_RequiresScope(t *testing.T) {
	f := setupTwoOrgs(t)
	src := client.NewAssistantSource(client.NewService(f.repo, client.ServiceOptions{}))
	if _, err := src.Context(context.Background(), "x"); !errors.Is(err, scope.ErrUnauthorized) {
		t.Fatalf("err=%v", err)
	}
	noOrg := authctx.WithUser(context.Background(), authctx.User{ID: "u"})
	if _, err := src.Context(noOrg, "x"); !errors.Is(err, scope.ErrNoActiveOrg) {
		t.Fatalf("err=%v", err)
	}
}

type gate bool

func (g gate) Enabled() bool { return bool(g) }

// Handler.SetAssistant / assistantProps se ejercitan por la prop de la ficha en
// buildShowProps; aquí se fija la regla Enabled = módulo encendido Y assistant.use.
func TestHandler_AssistantPropsRule(t *testing.T) {
	for _, tc := range []struct {
		name    string
		gate    client.AssistantGate
		role    string
		enabled bool
	}{
		{"no gate wired", nil, orgctx.RoleOwner, false},
		{"module off", gate(false), orgctx.RoleOwner, false},
		{"module on, owner", gate(true), orgctx.RoleOwner, true},
		{"module on, admin", gate(true), orgctx.RoleAdmin, true},
		{"module on, member without permission", gate(true), orgctx.RoleMember, false},
	} {
		h := client.NewHandler(nil, nil, config.Config{})
		if tc.gate != nil {
			h.SetAssistant(tc.gate)
		}
		ctx := ctxFor(context.Background(), scope.Scope{UserID: "u", OrgID: "o"}, tc.role)
		if got := h.AssistantProps(ctx).Enabled; got != tc.enabled {
			t.Errorf("%s: enabled=%v, want %v", tc.name, got, tc.enabled)
		}
	}
}
