package onboard

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
)

// ErrUserNotFound is returned when no user matches the e-mail.
var ErrUserNotFound = errors.New("usuario no encontrado")

// SetPlatformRole sets the GLOBAL platform role (users.role) of the user with the
// given e-mail and returns the user id. This is the only supported way to create
// or remove a platform operator (see cmd/platform-admin): the UI and the sign-up
// flow can never grant it. Role must be authctx.RoleAdmin or authctx.RoleUser.
func SetPlatformRole(ctx context.Context, db *sql.DB, email, role string) (string, error) {
	role, err := authctx.NormalizePlatformRole(role)
	if err != nil {
		return "", err
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return "", errors.New("correo obligatorio")
	}
	var id string
	err = db.QueryRowContext(ctx,
		`UPDATE users SET role = $1 WHERE LOWER(email) = $2 RETURNING id`, role, email,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("%w: %s", ErrUserNotFound, email)
	}
	if err != nil {
		return "", fmt.Errorf("set platform role: %w", err)
	}
	return id, nil
}

// ListPlatformAdmins returns the e-mails of every user with the platform admin role.
func ListPlatformAdmins(ctx context.Context, db *sql.DB) ([]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT email FROM users WHERE role = $1 ORDER BY email`, authctx.RoleAdmin)
	if err != nil {
		return nil, fmt.Errorf("list platform admins: %w", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var e string
		if err := rows.Scan(&e); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
