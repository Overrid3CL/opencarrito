package client

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/google/uuid"
)

const DefaultPageSize = 10

type Service struct {
	repo        Repository
	audit       *audit.Logger
	auditLog    *audit.Recorder
	strictEmail bool
}

type ServiceOptions struct {
	Audit       *audit.Logger
	// AuditLog registra las acciones en audit_log (Configuración -> Auditoría). Opcional.
	AuditLog    *audit.Recorder
	StrictEmail bool // RB-CLI-07: unique primary email per org (enable when policy confirmed)
}

func NewService(repo Repository, opts ServiceOptions) *Service {
	return &Service{repo: repo, audit: opts.Audit, auditLog: opts.AuditLog, strictEmail: opts.StrictEmail}
}

func (s *Service) List(ctx context.Context, f Filter) ([]ListItem, int, error) {
	sc, err := scope.RequireOrg(ctx)
	if err != nil {
		return nil, 0, err
	}
	if f.PageSize <= 0 {
		f.PageSize = DefaultPageSize
	}
	if f.Page <= 0 {
		f.Page = 1
	}
	return s.repo.List(ctx, sc, f)
}

func (s *Service) Get(ctx context.Context, id string) (ClientDetail, error) {
	sc, err := scope.RequireOrg(ctx)
	if err != nil {
		return ClientDetail{}, err
	}
	return s.repo.GetDetail(ctx, sc, id)
}

func (s *Service) ListLeadSources(ctx context.Context) ([]LeadSource, error) {
	sc, err := scope.RequireOrg(ctx)
	if err != nil {
		return nil, err
	}
	return s.repo.ListLeadSources(ctx, sc)
}

func (s *Service) Create(ctx context.Context, in BundleInput) (ClientDetail, error) {
	sc, err := scope.RequireOrg(ctx)
	if err != nil {
		return ClientDetail{}, err
	}
	if err := s.validateBundle(ctx, sc, in, ""); err != nil {
		return ClientDetail{}, err
	}
	c, locs, contacts := s.buildEntities(sc, "", in, nil)
	detail, err := s.repo.CreateBundle(ctx, sc, c, locs, contacts)
	if err != nil {
		return ClientDetail{}, err
	}
	s.recordAudit(ctx, sc, "created", c.ID, in.Name)
	s.recordAuditLog(ctx, sc, audit.ActionClientCreated, c.ID, in.Name, nil)
	return detail, nil
}

func (s *Service) Update(ctx context.Context, id string, in BundleInput) (ClientDetail, error) {
	sc, err := scope.RequireOrg(ctx)
	if err != nil {
		return ClientDetail{}, err
	}
	existing, err := s.repo.GetDetail(ctx, sc, id)
	if err != nil {
		return ClientDetail{}, err
	}
	if existing.Client.Status == StatusArchived {
		return ClientDetail{}, ErrArchived
	}
	in = preserveBundleFromExisting(existing, in)
	if err := s.validateBundle(ctx, sc, in, id); err != nil {
		return ClientDetail{}, err
	}
	c, locs, contacts := s.buildEntities(sc, id, in, &existing)
	detail, err := s.repo.UpdateBundle(ctx, sc, c, locs, contacts)
	if err != nil {
		return ClientDetail{}, err
	}
	s.recordAudit(ctx, sc, "updated", id, in.Name)
	s.recordAuditLog(ctx, sc, audit.ActionClientUpdated, id, in.Name, map[string]any{
		"fields": changedClientFields(existing.Client, c, len(existing.Locations), len(locs), len(existing.Contacts), len(contacts)),
	})
	return detail, nil
}

func (s *Service) Archive(ctx context.Context, id string) error {
	sc, err := scope.RequireOrg(ctx)
	if err != nil {
		return err
	}
	detail, err := s.repo.GetDetail(ctx, sc, id)
	if err != nil {
		return err
	}
	if err := s.repo.Archive(ctx, sc, id); err != nil {
		return err
	}
	s.recordAudit(ctx, sc, "archived", id, detail.Client.Name)
	s.recordAuditLog(ctx, sc, audit.ActionClientArchived, id, detail.Client.Name, nil)
	return nil
}

func (s *Service) Restore(ctx context.Context, id string) error {
	sc, err := scope.RequireOrg(ctx)
	if err != nil {
		return err
	}
	detail, err := s.repo.GetDetail(ctx, sc, id)
	if err != nil {
		return err
	}
	if err := s.repo.Restore(ctx, sc, id); err != nil {
		return err
	}
	s.recordAudit(ctx, sc, "restored", id, detail.Client.Name)
	s.recordAuditLog(ctx, sc, audit.ActionClientRestored, id, detail.Client.Name, nil)
	return nil
}

func (s *Service) UpdateInternalNotes(ctx context.Context, id, notes string) error {
	sc, err := scope.RequireOrg(ctx)
	if err != nil {
		return err
	}
	detail, err := s.repo.GetDetail(ctx, sc, id)
	if err != nil {
		return err
	}
	if detail.Client.Status == StatusArchived {
		return ErrArchived
	}
	return s.repo.UpdateInternalNotes(ctx, sc, id, notes)
}

// preserveBundleFromExisting keeps stored values when the show-page modals send an
// incomplete bundle (e.g. tax_id omitted while editing only the primary contact).
func preserveBundleFromExisting(existing ClientDetail, in BundleInput) BundleInput {
	if strings.TrimSpace(in.TaxID) == "" {
		in.TaxID = existing.Client.TaxID
	}
	if strings.TrimSpace(in.SourceID) == "" {
		in.SourceID = existing.Client.SourceID
	}
	if strings.TrimSpace(in.InternalNotes) == "" {
		in.InternalNotes = existing.Client.InternalNotes
	}
	if strings.TrimSpace(in.CustomData) == "" || strings.TrimSpace(in.CustomData) == "{}" {
		if cd := strings.TrimSpace(existing.Client.CustomData); cd != "" {
			in.CustomData = cd
		}
	}
	existingAddr := parseAddressJSON(existing.Client.PrimaryAddress)
	if strings.TrimSpace(in.PrimaryAddress.Street1) == "" && strings.TrimSpace(existingAddr.Street1) != "" {
		in.PrimaryAddress = existingAddr
	}
	return in
}

func (s *Service) validateBundle(ctx context.Context, sc scope.Scope, in BundleInput, excludeID string) error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return ErrInvalidName
	}
	if in.ClientType != ClientTypePersona && in.ClientType != ClientTypeEmpresa {
		return ErrInvalidType
	}
	if in.ClientType == ClientTypePersona {
		in.LegalName = ""
	}
	if !bundleHasContact(in) {
		return ErrContactRequired
	}
	if countAllBilling(in) > 1 {
		return ErrBillingContact
	}
	if in.ClientType == ClientTypeEmpresa && strings.TrimSpace(in.TaxID) == "" {
		return ErrTaxIDRequired
	}
	if err := validateTaxID(in.TaxID); err != nil {
		return err
	}
	if err := validateAddressCountries(in.PrimaryAddress); err != nil {
		return err
	}
	for _, loc := range in.Locations {
		if strings.TrimSpace(loc.Name) == "" {
			return ErrInvalidName
		}
		if err := validateAddressCountries(loc.ServiceAddress); err != nil {
			return err
		}
		if !loc.BillingSameAsService {
			if err := validateAddressCountries(loc.BillingAddress); err != nil {
				return err
			}
		}
	}
	if s.strictEmail {
		email := strings.TrimSpace(strings.ToLower(in.PrimaryContactEmail))
		if email != "" {
			exists, err := s.repo.ExistsPrimaryEmail(ctx, sc, email, excludeID)
			if err != nil {
				return err
			}
			if exists {
				return ErrDuplicateEmail
			}
		}
	}
	return nil
}

// buildEntities arma las entidades a persistir. Los IDs de ubicaciones y contactos
// que vienen del formulario NO se confían: solo se conservan si pertenecen al
// cliente existente (existing != nil). Cualquier otro ID, incluido uno que
// pertenezca a otra organización, se reemplaza por un UUID nuevo; así un payload
// manipulado no puede colisionar con filas de otro tenant (ni revelar su existencia).
func (s *Service) buildEntities(sc scope.Scope, clientID string, in BundleInput, existing *ClientDetail) (Client, []Location, []Contact) {
	ownLocs, ownContacts := map[string]bool{}, map[string]bool{}
	if existing != nil {
		for _, l := range existing.Locations {
			ownLocs[l.ID] = true
		}
		for _, c := range existing.Contacts {
			ownContacts[c.ID] = true
		}
	}
	locIDs := map[string]string{} // ID enviado -> ID efectivo
	if clientID == "" {
		clientID = uuid.NewString()
	}
	customData := in.CustomData
	if customData == "" {
		customData = "{}"
	}
	c := Client{
		ID:                  clientID,
		ClientType:          in.ClientType,
		Name:                in.Name,
		LegalName:           strings.TrimSpace(in.LegalName),
		TaxID:               sanitizeTaxID(in.TaxID),
		PrimaryAddress:      marshalAddress(in.PrimaryAddress),
		InternalNotes:       strings.TrimSpace(in.InternalNotes),
		SourceID:            strings.TrimSpace(in.SourceID),
		Status:              StatusActive,
		PrimaryContactName:      strings.TrimSpace(in.PrimaryContactName),
		PrimaryContactPhone:     strings.TrimSpace(in.PrimaryContactPhone),
		PrimaryContactEmail:     strings.TrimSpace(in.PrimaryContactEmail),
		PrimaryContactRole:      strings.TrimSpace(in.PrimaryContactRole),
		PrimaryContactIsBilling: in.PrimaryContactIsBilling,
		CustomData:              customData,
	}
	var locs []Location
	for _, li := range in.Locations {
		id := uuid.NewString()
		if ownLocs[li.ID] {
			id = li.ID
		}
		if li.ID != "" {
			locIDs[li.ID] = id
		}
		billingAddr := li.BillingAddress
		if li.BillingSameAsService {
			billingAddr = li.ServiceAddress
		}
		cd := li.CustomData
		if cd == "" {
			cd = "{}"
		}
		locs = append(locs, Location{
			ID:                   id,
			ClientID:             clientID,
			Name:                 strings.TrimSpace(li.Name),
			ServiceAddress:       marshalAddress(li.ServiceAddress),
			TaxRateID:            strings.TrimSpace(li.TaxRateID),
			BillingSameAsService: li.BillingSameAsService,
			BillingAddress:       marshalAddress(billingAddr),
			AccessNotes:          strings.TrimSpace(li.AccessNotes),
			InternalNotes:        strings.TrimSpace(li.InternalNotes),
			CustomData:           cd,
		})
	}
	var contacts []Contact
	for _, ci := range in.Contacts {
		if strings.TrimSpace(ci.Name) == "" {
			continue
		}
		id := uuid.NewString()
		if ownContacts[ci.ID] {
			id = ci.ID
		}
		locationID := strings.TrimSpace(ci.ClientLocationID)
		if mapped, ok := locIDs[locationID]; ok {
			locationID = mapped
		}
		cd := ci.CustomData
		if cd == "" {
			cd = "{}"
		}
		contacts = append(contacts, Contact{
			ID:               id,
			ClientID:         clientID,
			ClientLocationID: locationID,
			Name:             strings.TrimSpace(ci.Name),
			Role:             strings.TrimSpace(ci.Role),
			Email:            strings.TrimSpace(ci.Email),
			Phone:            strings.TrimSpace(ci.Phone),
			IsBillingContact: ci.IsBillingContact,
			CustomData:       cd,
		})
	}
	return c, locs, contacts
}

func (s *Service) recordAudit(ctx context.Context, sc scope.Scope, action, clientID, name string) {
	if s.audit == nil {
		return
	}
	snap, _ := json.Marshal(map[string]string{"action": action, "name": name})
	_ = s.audit.Record(ctx, audit.Event{
		OrgID:         sc.OrgID,
		EntityType:    "client",
		EntityID:      clientID,
		FromState:     "",
		ToState:       action,
		ActorUserID:   sc.UserID,
		Snapshot:      string(snap),
	})
}
