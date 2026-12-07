package organization

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/industry"
	"github.com/Overrid3CL/opencarrito/internal/platform/mail"
	"github.com/Overrid3CL/opencarrito/internal/platform/modules"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
	"github.com/google/uuid"
)

var (
	ErrNotFound          = errors.New("not found")
	ErrSlugTaken         = errors.New("slug already taken")
	ErrAlreadyMember     = errors.New("already a member")
	ErrLastOwner         = errors.New("cannot remove the last owner")
	ErrInvalidSlug       = errors.New("slug must be lowercase letters, numbers, and hyphens (max 50 chars)")
	ErrInvalidName       = errors.New("name must be between 2 and 80 characters")
	ErrInvalidLegalName  = errors.New("legal name must be at most 120 characters")
	ErrInvalidModule     = errors.New("unknown module")
	ErrInvalidModuleFlag = errors.New("unknown module flag")
	ErrInvitationUsed    = errors.New("invitation already used")
	ErrInvitationExp     = errors.New("invitation has expired")
	ErrInvitationEmail   = errors.New("esta invitación es para otro correo")
	ErrForbiddenRole     = errors.New("solo el propietario puede modificar a propietarios o administradores")
	ErrInvalidRole       = errors.New("rol no reconocido")
	ErrInvalidIndustry   = errors.New("rubro no reconocido")
)

var slugRE = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

const invitationTTL = 72 * time.Hour

type Service struct {
	repo         Repository
	cfg          config.Config
	mailer       mail.Mailer
	logos        *OrgLogoStore
	onOrgCreated func(ctx context.Context, orgID string) error
	seatChecker  SeatChecker
	audit        *audit.Recorder
	roles        RolesRepository          // RBAC: ver roles_service.go
	grants       *permission.CachedGrants // caché de permisos que se invalida al editar un rol
}

// SetAudit enciende el registro de auditoría de acciones administrativas
// (audit_log). Sin él (tests, CLIs) el servicio funciona igual, sin registrar.
func (s *Service) SetAudit(a *audit.Recorder) { s.audit = a }

// SeatChecker validates org seat limits before inviting members.
type SeatChecker interface {
	CanAddSeat(ctx context.Context, orgID string) error
}

func NewService(repo Repository, cfg config.Config, mailer mail.Mailer) *Service {
	return NewServiceWithLogoStore(repo, cfg, mailer, nil)
}

func NewServiceWithLogoStore(repo Repository, cfg config.Config, mailer mail.Mailer, logos *OrgLogoStore) *Service {
	return &Service{repo: repo, cfg: cfg, mailer: mailer, logos: logos}
}

func (s *Service) LogoStore() *OrgLogoStore {
	return s.logos
}

func (s *Service) SetOnOrgCreated(fn func(ctx context.Context, orgID string) error) {
	s.onOrgCreated = fn
}

func (s *Service) SetSeatChecker(sc SeatChecker) {
	s.seatChecker = sc
}

// ── Single-tenant helpers ─────────────────────────────────────────────────────

const DefaultOrgSlug = "default"
const DefaultOrgName = "Default"

// EnsureDefaultOrg gets or creates the single shared organization used in
// single-tenant mode, and ensures userID is a member of it.
func (s *Service) EnsureDefaultOrg(ctx context.Context, userID string) (Organization, error) {
	org, err := s.repo.GetOrgBySlug(ctx, DefaultOrgSlug)
	if err == nil {
		memberID := uuid.New().String()
		_, _ = s.repo.AddMember(ctx, memberID, org.ID, userID, "member")
		return org, nil
	}
	id := uuid.New().String()
	org, err = s.repo.CreateOrg(ctx, id, DefaultOrgName, DefaultOrgSlug, industry.Default, userID)
	if err != nil {
		return Organization{}, err
	}
	memberID := uuid.New().String()
	if _, err := s.repo.AddMember(ctx, memberID, org.ID, userID, "owner"); err != nil {
		return Organization{}, err
	}
	if s.onOrgCreated != nil {
		_ = s.onOrgCreated(ctx, org.ID)
	}
	return org, nil
}

// ── Organizations ─────────────────────────────────────────────────────────────

func (s *Service) CreateOrg(ctx context.Context, name, industryCode, createdBy string) (Organization, error) {
	return s.CreateOrgWithSlug(ctx, name, slugify(name), industryCode, createdBy)
}

// CreateOrgWithSlug creates a tenant with an explicit slug (CLI onboarding).
func (s *Service) CreateOrgWithSlug(ctx context.Context, name, slug, industryCode, createdBy string) (Organization, error) {
	if err := validateName(name); err != nil {
		return Organization{}, err
	}
	slug = strings.TrimSpace(strings.ToLower(slug))
	if err := validateSlug(slug); err != nil {
		return Organization{}, err
	}
	industryCode = strings.TrimSpace(industryCode)
	if industryCode == "" {
		industryCode = industry.Default
	}
	if !industry.Valid(industryCode) {
		return Organization{}, ErrInvalidIndustry
	}
	if _, err := s.repo.GetOrgBySlug(ctx, slug); err == nil {
		return Organization{}, ErrSlugTaken
	}
	id := uuid.New().String()
	org, err := s.repo.CreateOrg(ctx, id, name, slug, industryCode, createdBy)
	if err != nil {
		return Organization{}, err
	}
	memberID := uuid.New().String()
	if _, err := s.repo.AddMember(ctx, memberID, org.ID, createdBy, "owner"); err != nil {
		return Organization{}, err
	}
	if s.onOrgCreated != nil {
		if err := s.onOrgCreated(ctx, org.ID); err != nil {
			return Organization{}, err
		}
	}
	return org, nil
}

func (s *Service) GetOrgByID(ctx context.Context, id string) (Organization, error) {
	return s.repo.GetOrgByID(ctx, id)
}

func (s *Service) GetOrgBySlug(ctx context.Context, slug string) (Organization, error) {
	return s.repo.GetOrgBySlug(ctx, slug)
}

func (s *Service) ListOrgsByUser(ctx context.Context, userID string) ([]Organization, error) {
	return s.repo.ListOrgsByUser(ctx, userID)
}

func (s *Service) UpdateOrg(ctx context.Context, id string, upd OrgUpdate) (Organization, error) {
	if err := validateName(upd.Name); err != nil {
		return Organization{}, err
	}
	if err := validateLegalName(upd.LegalName); err != nil {
		return Organization{}, err
	}
	if len(strings.TrimSpace(upd.TradeName)) > 120 {
		return Organization{}, errors.New("nombre comercial demasiado largo (máx 120)")
	}
	upd.LegalName = strings.TrimSpace(upd.LegalName)
	upd.IndustryCode = strings.TrimSpace(upd.IndustryCode)
	if upd.IndustryCode != "" && !industry.Valid(upd.IndustryCode) {
		return Organization{}, ErrInvalidIndustry
	}
	slug := slugify(upd.Name)
	existing, err := s.repo.GetOrgBySlug(ctx, slug)
	if err == nil && existing.ID != id {
		return Organization{}, ErrSlugTaken
	}
	var before Organization
	if s.audit != nil {
		before, _ = s.repo.GetOrgByID(ctx, id)
	}
	org, err := s.repo.UpdateOrg(ctx, id, upd, slug)
	if err != nil {
		return org, err
	}
	if changed := changedOrgFields(before, upd); len(changed) > 0 {
		meta := map[string]any{"fields": changed}
		if slices.Contains(changed, "industry_code") {
			// Industry codes are registry keys, not personal data: from/to are
			// what an auditor needs to reconstruct the vocabulary change.
			meta["industry_from"] = industry.Get(before.IndustryCode).Code
			meta["industry_to"] = upd.IndustryCode
		}
		s.audit.Record(ctx, audit.Entry{OrgID: id, Action: audit.ActionOrganizationUpdated,
			EntityType: audit.EntityOrganization, EntityID: id, Metadata: meta})
	}
	return org, nil
}

func (s *Service) DeleteOrg(ctx context.Context, id string) error {
	var before Organization
	if s.audit != nil {
		before, _ = s.repo.GetOrgByID(ctx, id)
	}
	if err := s.repo.DeleteOrg(ctx, id); err != nil {
		return err
	}
	// audit_log se borra en cascada con la organización, así que este evento solo
	// puede quedar en el log de la aplicación (ver docs/auditoria.md).
	if s.audit != nil {
		row, _ := audit.Resolve(ctx, audit.Entry{OrgID: id, Action: audit.ActionOrganizationDeleted})
		slog.Warn("audit: organization deleted", "org_id", id, "org_slug", before.Slug,
			"actor_type", row.ActorType, "actor_id", row.ActorID, "actor", row.ActorLabel,
			"impersonator_id", row.ImpersonatorID, "ip", row.IP)
	}
	return nil
}

func (s *Service) SetModuleEnabled(ctx context.Context, orgID, code string, enabled bool) (Organization, error) {
	if !modules.IsValid(code) {
		return Organization{}, ErrInvalidModule
	}
	org, err := s.repo.GetOrgByID(ctx, orgID)
	if err != nil {
		return Organization{}, err
	}
	current := append([]string(nil), org.EnabledModules...)
	if enabled {
		if !modules.IsEnabled(current, code) {
			current = append(current, code)
		}
	} else {
		next := current[:0]
		for _, c := range current {
			if c != code {
				next = append(next, c)
			}
		}
		current = next
	}
	updated, err := s.repo.UpdateEnabledModules(ctx, orgID, current)
	if err == nil {
		s.audit.Record(ctx, audit.Entry{OrgID: orgID, Action: audit.ActionOrganizationModuleSet,
			EntityType: audit.EntityOrganization, EntityID: orgID, Metadata: map[string]any{"module": code, "enabled": enabled}})
	}
	return updated, err
}

func (s *Service) SetModuleFlag(ctx context.Context, orgID, module, flag string, enabled bool) (Organization, error) {
	if !modules.IsKnownModule(module) || !modules.IsValidFlag(module, flag) {
		return Organization{}, ErrInvalidModuleFlag
	}
	org, err := s.repo.GetOrgByID(ctx, orgID)
	if err != nil {
		return Organization{}, err
	}
	settings := cloneModuleSettings(org.ModuleSettings)
	if settings[module] == nil {
		settings[module] = map[string]bool{}
	}
	settings[module][flag] = enabled
	updated, err := s.repo.UpdateModuleSettings(ctx, orgID, settings)
	if err == nil {
		s.audit.Record(ctx, audit.Entry{OrgID: orgID, Action: audit.ActionOrganizationFlagSet,
			EntityType: audit.EntityOrganization, EntityID: orgID,
			Metadata: map[string]any{"module": module, "flag": flag, "enabled": enabled}})
	}
	return updated, err
}

func (s *Service) ModuleFlagEnabled(ctx context.Context, orgID, module, flag string) (bool, error) {
	org, err := s.repo.GetOrgByID(ctx, orgID)
	if err != nil {
		return false, err
	}
	return modules.FlagEnabled(org.ModuleSettings, module, flag), nil
}

func cloneModuleSettings(in modules.ModuleSettings) modules.ModuleSettings {
	out := modules.ModuleSettings{}
	for mod, flags := range in {
		out[mod] = map[string]bool{}
		for k, v := range flags {
			out[mod][k] = v
		}
	}
	return out
}

func (s *Service) ListTaxRates(ctx context.Context, orgID string) ([]TaxRate, error) {
	return s.repo.ListTaxRates(ctx, orgID)
}

func (s *Service) UpsertTaxRate(ctx context.Context, orgID, id, name string, percent float64, isDefault bool) (TaxRate, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return TaxRate{}, errors.New("nombre obligatorio")
	}
	if id != "" {
		tr, err := s.repo.UpdateTaxRate(ctx, TaxRate{ID: id, OrgID: orgID, Name: name, Percent: percent, IsDefault: isDefault})
		if err == nil {
			s.recordTaxRate(ctx, audit.ActionTaxRateUpdated, tr)
		}
		return tr, err
	}
	// La primera tasa de la organización se marca como predeterminada
	// automáticamente, aunque el usuario no active la casilla: así
	// /settings/general y las cotizaciones siempre tienen un IVA por defecto.
	if !isDefault {
		existing, err := s.repo.ListTaxRates(ctx, orgID)
		if err != nil {
			return TaxRate{}, err
		}
		if len(existing) == 0 {
			isDefault = true
		}
	}
	tr, err := s.repo.CreateTaxRate(ctx, TaxRate{OrgID: orgID, Name: name, Percent: percent, IsDefault: isDefault})
	if err == nil {
		s.recordTaxRate(ctx, audit.ActionTaxRateCreated, tr)
	}
	return tr, err
}

func (s *Service) DeleteTaxRate(ctx context.Context, orgID, id string) error {
	var before TaxRate
	if s.audit != nil {
		before, _ = s.repo.GetTaxRate(ctx, orgID, id)
	}
	if err := s.repo.DeleteTaxRate(ctx, orgID, id); err != nil {
		return err
	}
	before.OrgID, before.ID = orgID, id
	s.recordTaxRate(ctx, audit.ActionTaxRateDeleted, before)
	return nil
}

func (s *Service) SetDefaultTaxRate(ctx context.Context, orgID, id string) error {
	if err := s.repo.SetDefaultTaxRate(ctx, orgID, id); err != nil {
		return err
	}
	var tr TaxRate
	if s.audit != nil {
		tr, _ = s.repo.GetTaxRate(ctx, orgID, id)
	}
	tr.OrgID, tr.ID = orgID, id
	s.recordTaxRate(ctx, audit.ActionTaxRateSetDefault, tr)
	return nil
}

func (s *Service) GetDefaultTaxRate(ctx context.Context, orgID string) (TaxRate, error) {
	return s.repo.GetDefaultTaxRate(ctx, orgID)
}

func (s *Service) GetTaxRate(ctx context.Context, orgID, id string) (TaxRate, error) {
	return s.repo.GetTaxRate(ctx, orgID, id)
}

// ── Members ───────────────────────────────────────────────────────────────────

func (s *Service) ListMembers(ctx context.Context, orgID string) ([]Member, error) {
	return s.repo.ListMembers(ctx, orgID)
}

func (s *Service) MemberDisplayName(ctx context.Context, orgID, userID string) (string, error) {
	m, err := s.repo.GetMember(ctx, orgID, userID)
	if err != nil {
		return "", err
	}
	if name := strings.TrimSpace(m.DisplayName); name != "" {
		return name, nil
	}
	return strings.TrimSpace(m.Email), nil
}

func (s *Service) UpdateMemberRole(ctx context.Context, orgID, callerRole, userID, role string) error {
	if role == "owner" {
		return errors.New("cannot promote to owner via this operation")
	}
	target, err := s.repo.GetMember(ctx, orgID, userID)
	if err != nil {
		return err
	}
	// Only an owner may change the role of an owner or another admin (AC-06).
	if callerRole != "owner" && (target.Role == "owner" || target.Role == "admin") {
		return ErrForbiddenRole
	}
	// Demoting the only owner would leave the organization without anyone able
	// to manage it, same invariant RemoveMember enforces.
	if target.Role == "owner" && role != "owner" {
		n, err := s.repo.CountOwners(ctx, orgID)
		if err != nil {
			return err
		}
		if n <= 1 {
			return ErrLastOwner
		}
	}
	if err := s.repo.UpdateMemberRole(ctx, orgID, userID, role); err != nil {
		return err
	}
	s.audit.Record(ctx, audit.Entry{OrgID: orgID, Action: audit.ActionMemberRoleChanged,
		EntityType: audit.EntityMember, EntityID: userID,
		Metadata: map[string]any{"email": target.Email, "from": target.Role, "to": role}})
	return nil
}

func (s *Service) RemoveMember(ctx context.Context, orgID, callerRole, userID string) error {
	m, err := s.repo.GetMember(ctx, orgID, userID)
	if err != nil {
		return err
	}
	// Only an owner may remove an owner or another admin (AC-06).
	if callerRole != "owner" && (m.Role == "owner" || m.Role == "admin") {
		return ErrForbiddenRole
	}
	if m.Role == "owner" {
		n, err := s.repo.CountOwners(ctx, orgID)
		if err != nil {
			return err
		}
		if n <= 1 {
			return ErrLastOwner
		}
	}
	if err := s.repo.RemoveMember(ctx, orgID, userID); err != nil {
		return err
	}
	s.audit.Record(ctx, audit.Entry{OrgID: orgID, Action: audit.ActionMemberRemoved,
		EntityType: audit.EntityMember, EntityID: userID,
		Metadata: map[string]any{"email": m.Email, "role": m.Role}})
	return nil
}

// ── Invitations ───────────────────────────────────────────────────────────────

func (s *Service) InviteMember(ctx context.Context, orgID, email, role, invitedBy string) (Invitation, error) {
	org, err := s.repo.GetOrgByID(ctx, orgID)
	if err != nil {
		return Invitation{}, err
	}
	if s.seatChecker != nil {
		if err := s.seatChecker.CanAddSeat(ctx, orgID); err != nil {
			return Invitation{}, err
		}
	}
	raw, hash, err := newToken()
	if err != nil {
		return Invitation{}, err
	}
	id := uuid.New().String()
	inv, err := s.repo.CreateInvitation(ctx, id, orgID, email, role, invitedBy, hash, time.Now().Add(invitationTTL))
	if err != nil {
		return Invitation{}, err
	}
	s.audit.Record(ctx, audit.Entry{OrgID: orgID, Action: audit.ActionMemberInvited,
		EntityType: audit.EntityInvitation, EntityID: inv.ID,
		Metadata: map[string]any{"email": email, "role": role}})
	go s.sendInvitationEmail(email, org.Name, raw)
	return inv, nil
}

func (s *Service) ListPendingInvitations(ctx context.Context, orgID string) ([]Invitation, error) {
	return s.repo.ListPendingInvitations(ctx, orgID)
}

func (s *Service) AcceptInvitation(ctx context.Context, rawToken, userID, userEmail string) (Organization, error) {
	hash := hashToken(rawToken)
	inv, err := s.repo.FindInvitationByToken(ctx, hash)
	if err != nil {
		return Organization{}, ErrNotFound
	}
	if inv.AcceptedAt != nil {
		return Organization{}, ErrInvitationUsed
	}
	if time.Now().After(inv.ExpiresAt) {
		return Organization{}, ErrInvitationExp
	}
	// The invitation must be redeemed by the invited email, not any logged-in
	// user who happens to hold the token (AC-10).
	if !strings.EqualFold(strings.TrimSpace(userEmail), strings.TrimSpace(inv.Email)) {
		return Organization{}, ErrInvitationEmail
	}
	if _, err := s.repo.AcceptInvitation(ctx, hash); err != nil {
		return Organization{}, err
	}
	memberID := uuid.New().String()
	if _, err := s.addInvitedMember(ctx, memberID, inv, userID); err != nil {
		if !errors.Is(err, ErrAlreadyMember) {
			return Organization{}, err
		}
	}
	s.audit.Record(ctx, audit.Entry{
		OrgID:      inv.OrganizationID,
		Actor:      &audit.Actor{Type: audit.ActorUser, ID: userID, Label: userEmail},
		Action:     audit.ActionInvitationAccepted,
		EntityType: audit.EntityInvitation, EntityID: inv.ID,
		Metadata: map[string]any{"email": inv.Email, "role": inv.Role},
	})
	return s.repo.GetOrgByID(ctx, inv.OrganizationID)
}

func (s *Service) RevokeInvitation(ctx context.Context, id, orgID string) error {
	if err := s.repo.RevokeInvitation(ctx, id, orgID); err != nil {
		return err
	}
	s.audit.Record(ctx, audit.Entry{OrgID: orgID, Action: audit.ActionInvitationRevoked,
		EntityType: audit.EntityInvitation, EntityID: id})
	return nil
}

// FindInvitationByToken looks up a raw invitation token for the accept page.
func (s *Service) FindInvitationByToken(ctx context.Context, rawToken string) (Invitation, error) {
	hash := hashToken(rawToken)
	return s.repo.FindInvitationByToken(ctx, hash)
}

// ── Internal ──────────────────────────────────────────────────────────────────

func (s *Service) sendInvitationEmail(to, orgName, rawToken string) {
	link := fmt.Sprintf("%s/invitations/accept?token=%s", s.cfg.Auth.AppBaseURL, rawToken)
	body := fmt.Sprintf(
		"Has sido invitado a unirte a la organización %q en Opencarrito.\n\nAcepta la invitación aquí:\n%s\n\nEl enlace expira en 72 horas.",
		orgName, link,
	)
	_ = s.mailer.Send(context.Background(), mail.Message{
		To:      to,
		Subject: fmt.Sprintf("Invitación a %s en Opencarrito", orgName),
		Body:    body,
	})
}

func newToken() (raw, hash string, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return "", "", err
	}
	raw = base64.RawURLEncoding.EncodeToString(b)
	hash = hashToken(raw)
	return raw, hash, nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func validateName(name string) error {
	n := strings.TrimSpace(name)
	if len(n) < 2 || len(n) > 80 {
		return ErrInvalidName
	}
	return nil
}

func validateSlug(slug string) error {
	if !slugRE.MatchString(slug) {
		return ErrInvalidSlug
	}
	return nil
}

func validateLegalName(legalName string) error {
	if len(strings.TrimSpace(legalName)) > 120 {
		return ErrInvalidLegalName
	}
	return nil
}

var validRoles = map[string]bool{"admin": true, "member": true}

func validateRole(role string) error {
	if !validRoles[role] {
		return ErrInvalidRole
	}
	return nil
}

func slugify(name string) string {
	slug := strings.ToLower(name)
	slug = regexp.MustCompile(`[^a-z0-9\s-]`).ReplaceAllString(slug, "")
	slug = regexp.MustCompile(`[\s_]+`).ReplaceAllString(slug, "-")
	slug = regexp.MustCompile(`-+`).ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-")
	if len(slug) > 50 {
		slug = slug[:50]
	}
	if !slugRE.MatchString(slug) {
		slug = uuid.New().String()[:8]
	}
	return slug
}
