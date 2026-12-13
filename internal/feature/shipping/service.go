package shipping

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/comunacl"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
	"github.com/Overrid3CL/opencarrito/internal/platform/regioncl"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/google/uuid"
)

// modeStore es el modo de despacho de la tienda, que vive en la tabla stores.
// Lo implementa store.Service. Lock bloquea la fila de la tienda hasta el fin de
// tx: cambiar el modo y crear o borrar zonas de una organización se atienden de a uno.
type modeStore interface {
	LockShippingMode(ctx context.Context, tx *sql.Tx, orgID string) (string, error)
	SetShippingMode(ctx context.Context, tx *sql.Tx, orgID, mode string) error
}

// Service administra las zonas de despacho. Los métodos del panel exigen
// store.manage; ResolveZone lo usa el cálculo del pedido.
type Service struct {
	repo  Repository
	modes modeStore
	audit *audit.Recorder
	now   func() time.Time
}

func NewService(repo Repository, modes modeStore) *Service {
	return &Service{repo: repo, modes: modes, now: time.Now}
}

// SetAudit registra los cambios del panel. Un recorder nil no hace nada.
func (s *Service) SetAudit(rec *audit.Recorder) { s.audit = rec }

// SetClock reemplaza el reloj (tests).
func (s *Service) SetClock(now func() time.Time) { s.now = now }

func (s *Service) requireManage(ctx context.Context, sc scope.Scope) error {
	if sc.OrgID == "" || sc.UserID == "" {
		return ErrForbidden
	}
	m, ok := orgctx.OrgMemberFromContext(ctx)
	if !ok || m.OrgID != sc.OrgID || !permission.Can(ctx, store.PermManage) {
		return ErrForbidden
	}
	return nil
}

// List devuelve las zonas de la organización por nombre.
func (s *Service) List(ctx context.Context, sc scope.Scope) ([]Zone, error) {
	if err := s.requireManage(ctx, sc); err != nil {
		return nil, err
	}
	return s.repo.listZones(ctx, sc.OrgID)
}

// Get lee una zona de la organización. ErrNotFound si es de otra.
func (s *Service) Get(ctx context.Context, sc scope.Scope, id string) (Zone, error) {
	if err := s.requireManage(ctx, sc); err != nil {
		return Zone{}, err
	}
	return s.repo.get(ctx, sc.OrgID, id)
}

// Create guarda una zona nueva y la audita en la misma transacción.
func (s *Service) Create(ctx context.Context, sc scope.Scope, in Input) (Zone, error) {
	if err := s.requireManage(ctx, sc); err != nil {
		return Zone{}, err
	}
	areas, rates, fields := validate(in)
	if len(fields) > 0 {
		return Zone{}, &ValidationError{Fields: fields}
	}
	now := s.now().UTC()
	z := Zone{
		ID: uuid.NewString(), OrgID: sc.OrgID, Name: strings.TrimSpace(in.Name),
		Areas: areas, Rates: rates, CreatedAt: now, UpdatedAt: now,
	}
	tx, err := s.repo.begin(ctx)
	if err != nil {
		return Zone{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := s.modes.LockShippingMode(ctx, tx, sc.OrgID); err != nil {
		return Zone{}, err
	}
	n, err := s.repo.countZones(ctx, tx, sc.OrgID)
	if err != nil {
		return Zone{}, err
	}
	if n >= MaxZones {
		return Zone{}, &ValidationError{Fields: map[string]string{"name": "Puedes crear hasta 100 zonas."}}
	}
	if err := s.checkConflicts(ctx, tx, sc.OrgID, "", areas); err != nil {
		return Zone{}, err
	}
	if err := s.repo.insertZone(ctx, tx, z); err != nil {
		return Zone{}, translateWrite(err)
	}
	if err := s.record(ctx, tx, sc, audit.ActionShippingZoneCreated, z); err != nil {
		return Zone{}, err
	}
	if err := tx.Commit(); err != nil {
		return Zone{}, err
	}
	return z, nil
}

// Update cambia nombre, áreas y tarifas de una zona. No altera los pedidos ya creados.
func (s *Service) Update(ctx context.Context, sc scope.Scope, id string, in Input) (Zone, error) {
	if err := s.requireManage(ctx, sc); err != nil {
		return Zone{}, err
	}
	areas, rates, fields := validate(in)
	if len(fields) > 0 {
		return Zone{}, &ValidationError{Fields: fields}
	}
	tx, err := s.repo.begin(ctx)
	if err != nil {
		return Zone{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := s.modes.LockShippingMode(ctx, tx, sc.OrgID); err != nil {
		return Zone{}, err
	}
	current, err := s.repo.getZone(ctx, tx, sc.OrgID, id)
	if err != nil {
		return Zone{}, err
	}
	if err := s.checkConflicts(ctx, tx, sc.OrgID, id, areas); err != nil {
		return Zone{}, err
	}
	current.Name = strings.TrimSpace(in.Name)
	current.Areas, current.Rates = areas, rates
	current.UpdatedAt = s.now().UTC()
	if err := s.repo.replaceZone(ctx, tx, current); err != nil {
		return Zone{}, translateWrite(err)
	}
	if err := s.record(ctx, tx, sc, audit.ActionShippingZoneUpdated, current); err != nil {
		return Zone{}, err
	}
	if err := tx.Commit(); err != nil {
		return Zone{}, err
	}
	return current, nil
}

// Delete elimina una zona. Con el modo por zonas no deja eliminar la última
// (ErrLastZone). Los pedidos ya creados conservan el nombre y el costo.
func (s *Service) Delete(ctx context.Context, sc scope.Scope, id string) error {
	if err := s.requireManage(ctx, sc); err != nil {
		return err
	}
	tx, err := s.repo.begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	mode, err := s.modes.LockShippingMode(ctx, tx, sc.OrgID)
	if err != nil {
		return err
	}
	z, err := s.repo.getZone(ctx, tx, sc.OrgID, id)
	if err != nil {
		return err
	}
	if mode == store.ShippingModeZones {
		n, err := s.repo.countZones(ctx, tx, sc.OrgID)
		if err != nil {
			return err
		}
		if n <= 1 {
			return ErrLastZone
		}
	}
	if err := s.repo.deleteZone(ctx, tx, sc.OrgID, id); err != nil {
		return err
	}
	if err := s.record(ctx, tx, sc, audit.ActionShippingZoneDeleted, z); err != nil {
		return err
	}
	return tx.Commit()
}

// SetMode cambia el modo de despacho de la tienda («flat» o «zones»). Activar
// «zones» exige al menos una zona (ErrNoZones). Repetir el modo actual no hace
// nada ni se audita.
func (s *Service) SetMode(ctx context.Context, sc scope.Scope, mode string) error {
	if err := s.requireManage(ctx, sc); err != nil {
		return err
	}
	if mode != store.ShippingModeFlat && mode != store.ShippingModeZones {
		return &ValidationError{Fields: map[string]string{"mode": "Elige costo fijo o por zonas."}}
	}
	tx, err := s.repo.begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	current, err := s.modes.LockShippingMode(ctx, tx, sc.OrgID)
	if err != nil {
		return err
	}
	if current == mode {
		return nil
	}
	if mode == store.ShippingModeZones {
		n, err := s.repo.countZones(ctx, tx, sc.OrgID)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNoZones
		}
	}
	if err := s.modes.SetShippingMode(ctx, tx, sc.OrgID, mode); err != nil {
		return err
	}
	if err := s.audit.RecordTx(ctx, tx, audit.Entry{
		OrgID: sc.OrgID, Action: audit.ActionShippingModeChanged,
		EntityType: audit.EntityStore, EntityID: sc.OrgID,
		Metadata: map[string]any{"mode": mode, "previous_mode": current},
	}); err != nil {
		return err
	}
	return tx.Commit()
}

// ResolveZone resuelve el destino a su zona: la que contiene la comuna o, si no,
// la que contiene la región completa. Devuelve nil si ninguna lo cubre. No exige
// permiso: lo usa la cotización y el pedido de la API pública.
func (s *Service) ResolveZone(ctx context.Context, orgID, region, comunaCode string) (*pricing.Zone, error) {
	z, ok, err := s.repo.resolve(ctx, orgID, region, comunaCode)
	if err != nil || !ok {
		return nil, err
	}
	tiers := make([]pricing.Tier, len(z.Rates))
	for i, rt := range z.Rates {
		tiers[i] = pricing.Tier{MaxWeightGrams: rt.MaxWeightGrams, Price: amount.Minor(rt.Price)}
	}
	return &pricing.Zone{Name: z.Name, Tiers: tiers}, nil
}

func (s *Service) record(ctx context.Context, tx *sql.Tx, sc scope.Scope, action string, z Zone) error {
	return s.audit.RecordTx(ctx, tx, audit.Entry{
		OrgID: sc.OrgID, Action: action, EntityType: audit.EntityShippingZone, EntityID: z.ID,
		Metadata: map[string]any{"name": z.Name},
	})
}

// checkConflicts rechaza un área que otra zona ya tiene, nombrando esa zona.
func (s *Service) checkConflicts(ctx context.Context, tx *sql.Tx, orgID, exceptID string, areas []Area) error {
	conflicts, err := s.repo.areaConflicts(ctx, tx, orgID, exceptID, areas)
	if err != nil {
		return err
	}
	if len(conflicts) == 0 {
		return nil
	}
	msgs := make([]string, len(conflicts))
	for i, c := range conflicts {
		msgs[i] = areaLabel(c.Area) + " ya está en la zona " + c.ZoneName + "."
	}
	return &ValidationError{Fields: map[string]string{"areas": strings.Join(msgs, " ")}}
}

// translateWrite convierte los choques de unicidad que el chequeo previo no vio
// (dos altas a la vez) en errores de campo.
func translateWrite(err error) error {
	switch {
	case errors.Is(err, ErrDuplicateName):
		return &ValidationError{Fields: map[string]string{"name": "Ya existe una zona con ese nombre."}}
	case errors.Is(err, ErrAreaTaken):
		return &ValidationError{Fields: map[string]string{"areas": "Una de las áreas ya está en otra zona."}}
	}
	return err
}

// areaLabel nombra un área para los mensajes: «Providencia» o «Región X (toda la región)».
func areaLabel(a Area) string {
	if a.Whole() {
		name, _ := regioncl.Name(a.Region)
		return name + " (toda la región)"
	}
	if c, ok := comunacl.ByCode(a.ComunaCode); ok {
		return c.Name
	}
	return a.ComunaCode
}

// validate normaliza y valida la entrada. Devuelve las áreas (sin repetidas ni
// comunas de una región ya incluida completa) y las tarifas por límite
// ascendente, o los campos con error.
func validate(in Input) ([]Area, []Rate, map[string]string) {
	fields := map[string]string{}
	name := strings.TrimSpace(in.Name)
	if n := utf8.RuneCountInString(name); n < 1 || n > MaxNameLen {
		fields["name"] = "Ingresa un nombre de 1 a 60 caracteres."
	}
	areas := validateAreas(in, fields)
	rates := validateRates(in.Rates, fields)
	if len(fields) > 0 {
		return nil, nil, fields
	}
	return areas, rates, nil
}

func validateAreas(in Input, fields map[string]string) []Area {
	var areas []Area
	whole := map[string]bool{}
	for _, region := range in.Regions {
		region = strings.TrimSpace(region)
		if !regioncl.Valid(region) {
			fields["areas"] = "Hay una región que no es válida."
			return nil
		}
		if !whole[region] {
			whole[region] = true
			areas = append(areas, Area{Region: region})
		}
	}
	seen := map[string]bool{}
	for _, code := range in.Comunas {
		code = strings.TrimSpace(code)
		c, ok := comunacl.ByCode(code)
		if !ok {
			fields["areas"] = "Hay una comuna que no existe en la lista."
			return nil
		}
		// Una comuna de una región completa de la misma zona sobra.
		if whole[c.Region] || seen[code] {
			continue
		}
		seen[code] = true
		areas = append(areas, Area{Region: c.Region, ComunaCode: code})
	}
	if len(areas) == 0 {
		fields["areas"] = "Agrega al menos una región o una comuna."
	}
	return areas
}

func validateRates(in []RateInput, fields map[string]string) []Rate {
	if len(in) == 0 {
		fields["rates"] = "Agrega al menos una tarifa."
		return nil
	}
	if len(in) > MaxRatesPerZone {
		fields["rates"] = "Una zona admite hasta 20 tarifas."
		return nil
	}
	var rates []Rate
	seen := map[int64]bool{} // el sin límite se guarda como -1, igual que el índice único
	for i, ri := range in {
		key := "rates." + strconv.Itoa(i)
		rt := Rate{}
		ok := true
		maxText := strings.TrimSpace(ri.MaxWeightGrams)
		limit := int64(-1)
		if maxText != "" {
			n, valid := parseUint(maxText, MaxWeightGrams)
			if !valid {
				fields[key+".max_weight_grams"] = "El límite debe ser un entero de gramos, entre 0 y 100.000.000.000."
				ok = false
			} else {
				limit = n
				rt.MaxWeightGrams = &n
			}
		}
		price, valid := parseUint(strings.TrimSpace(ri.Price), MaxPrice)
		if !valid {
			fields[key+".price"] = "El precio debe ser un entero en pesos, entre 0 y 999.999.999.999."
			ok = false
		}
		rt.Price = price
		if ok {
			if seen[limit] {
				fields[key+".max_weight_grams"] = "Dos tarifas no pueden tener el mismo límite."
				ok = false
			}
			seen[limit] = true
		}
		if ok {
			rates = append(rates, rt)
		}
	}
	if len(fields) > 0 {
		return nil
	}
	slices.SortFunc(rates, func(a, b Rate) int {
		switch {
		case a.MaxWeightGrams == nil && b.MaxWeightGrams == nil:
			return 0
		case a.MaxWeightGrams == nil:
			return 1
		case b.MaxWeightGrams == nil:
			return -1
		}
		return cmp.Compare(*a.MaxWeightGrams, *b.MaxWeightGrams)
	})
	return rates
}

// parseUint lee un entero sin signo, sin puntos ni espacios, hasta max.
func parseUint(s string, max int64) (int64, bool) {
	if s == "" || len(s) > 12 {
		return 0, false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n > max {
		return 0, false
	}
	return n, true
}
