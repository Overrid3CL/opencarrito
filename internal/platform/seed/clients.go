package seed

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

func seedClients(ctx context.Context, db *sql.DB, orgID, userID string) error {
	if err := ensureLeadSources(ctx, db, orgID); err != nil {
		return err
	}
	demos := []struct {
		name, ctype, email, phone string
		legal, taxID                string
		locName                     string
	}{
		{"Juan Pérez", "persona_natural", "juan.demo@example.com", "+56911111111", "", "", "Casa Juan"},
		{"Servicios Andes SpA", "empresa", "contacto@andes.demo", "+56922222222", "Servicios Andes SpA", "12345678-5", "Oficina central"},
		{"María González", "persona_natural", "maria.demo@example.com", "", "María González", "", ""},
	}
	for _, d := range demos {
		if err := insertClientIfMissing(ctx, db, orgID, userID, d.name, d.ctype, d.legal, d.taxID, d.email, d.phone, d.locName); err != nil {
			return err
		}
	}
	return nil
}

func ensureLeadSources(ctx context.Context, db *sql.DB, orgID string) error {
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(1) FROM client_lead_sources WHERE org_id=$1`, orgID).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	now := time.Now().UTC()
	for i, label := range []string{"Referido", "Web", "WhatsApp"} {
		if _, err := db.ExecContext(ctx,
			`INSERT INTO client_lead_sources (id, org_id, label, sort_order, active, created_at) VALUES ($1,$2,$3,$4,1,$5)`,
			uuid.NewString(), orgID, label, i, now,
		); err != nil {
			return err
		}
	}
	return nil
}

func insertClientIfMissing(ctx context.Context, db *sql.DB, orgID, userID, name, ctype, legal, taxID, email, phone, locName string) error {
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(1) FROM clients WHERE org_id=$1 AND name=$2`, orgID, name).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		if taxID != "" {
			_, _ = db.ExecContext(ctx,
				`UPDATE clients SET tax_id=$1, updated_at=$2
				 WHERE org_id=$3 AND name=$4 AND client_type='empresa' AND COALESCE(tax_id,'')=''`,
				taxID, time.Now().UTC(), orgID, name,
			)
		}
		return nil
	}
	id := uuid.NewString()
	now := time.Now().UTC()
	addr, _ := json.Marshal(map[string]string{"street_1": "Av. Demo 100", "city": "Santiago", "country": "CL"})
	_, err := db.ExecContext(ctx,
		`INSERT INTO clients (id, org_id, client_type, name, legal_name, tax_id, primary_address, internal_notes,
		 status, primary_contact_name, primary_contact_phone, primary_contact_email, primary_contact_role,
		 custom_data, created_by, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,'','active',$4,$8,$9,'',$10,$11,$12,$12)`,
		id, orgID, ctype, name, legal, taxID, string(addr), phone, email, "{}", userID, now,
	)
	if err != nil {
		return fmt.Errorf("insert client: %w", err)
	}
	if locName != "" {
		locID := uuid.NewString()
		_, err = db.ExecContext(ctx,
			`INSERT INTO client_locations (id, client_id, org_id, name, service_address, billing_same_as_service,
			 billing_address, access_notes, internal_notes, custom_data, created_at, updated_at)
			 VALUES ($1,$2,$3,$4,$5,1,$5,'','','{}',$6,$6)`,
			locID, id, orgID, locName, string(addr), now,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func resetClientsData(ctx context.Context, db *sql.DB, orgID string) error {
	if orgID == "" {
		return nil
	}
	_, err := db.ExecContext(ctx, `DELETE FROM client_contacts WHERE org_id=$1`, orgID)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, `DELETE FROM client_locations WHERE org_id=$1`, orgID)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, `DELETE FROM clients WHERE org_id=$1`, orgID)
	return err
}
