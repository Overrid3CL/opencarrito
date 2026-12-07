package storage

import (
	"errors"
	"fmt"
	"path"
	"strings"
)

var ErrInvalidKey = errors.New("invalid storage key")

// OrgObjectKey builds a tenant-scoped key: orgs/{orgID}/{namespace}/{id}.
func OrgObjectKey(orgID, namespace, id string) string {
	return path.Join("orgs", orgID, namespace, id)
}

// UserObjectKey builds a user-scoped key: users/{userID}/{namespace}/{id}.
func UserObjectKey(userID, namespace, id string) string {
	return path.Join("users", userID, namespace, id)
}

func normalizeKey(key string) (string, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return "", ErrInvalidKey
	}
	clean := path.Clean(key)
	if clean != key || strings.Contains(clean, "..") {
		return "", ErrInvalidKey
	}
	return clean, nil
}

// ValidateOrgKey ensures key belongs to the given organization.
func ValidateOrgKey(key, orgID string) error {
	key, err := normalizeKey(key)
	if err != nil {
		return err
	}
	prefix := path.Join("orgs", orgID) + "/"
	if !strings.HasPrefix(key, prefix) {
		return fmt.Errorf("%w: org mismatch", ErrInvalidKey)
	}
	return nil
}

// ValidateUserKey ensures key belongs to the given user.
func ValidateUserKey(key, userID string) error {
	key, err := normalizeKey(key)
	if err != nil {
		return err
	}
	prefix := path.Join("users", userID) + "/"
	if !strings.HasPrefix(key, prefix) {
		return fmt.Errorf("%w: user mismatch", ErrInvalidKey)
	}
	return nil
}
