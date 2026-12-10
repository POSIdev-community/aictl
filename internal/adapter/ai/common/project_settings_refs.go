package common

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// MailProfileRef is a version-independent view of a mail profile.
type MailProfileRef struct {
	Id   uuid.UUID
	Name string
}

// PMGroupRef is a version-independent view of a pattern matching group.
type PMGroupRef struct {
	Id   uuid.UUID
	Name string
}

// ParseMailProfileID returns the UUID encoded in value or nil if value is empty or not a UUID.
func ParseMailProfileID(value string) *uuid.UUID {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	id, err := uuid.Parse(value)
	if err != nil {
		return nil
	}

	return &id
}

// NeedsMailProfileLookup reports whether the mail profile reference is a name that must be resolved on the server.
func NeedsMailProfileLookup(value string) bool {
	value = strings.TrimSpace(value)
	return value != "" && ParseMailProfileID(value) == nil
}

// ResolveMailProfileID resolves a mail profile name to its UUID.
// A name that is already a UUID is returned as is; an empty value yields nil.
// An unknown name is a hard error.
func ResolveMailProfileID(value string, profiles []MailProfileRef) (*uuid.UUID, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}

	if id := ParseMailProfileID(value); id != nil {
		return id, nil
	}

	for _, profile := range profiles {
		if profile.Name == value {
			id := profile.Id
			return &id, nil
		}
	}

	return nil, fmt.Errorf("mail profile %q not found", value)
}

// ResolvePMGroupIDs resolves pm group names to ids. An unknown name is a hard error.
func ResolvePMGroupIDs(names []string, groups []PMGroupRef) ([]uuid.UUID, error) {
	byName := make(map[string]uuid.UUID, len(groups))
	for _, group := range groups {
		byName[group.Name] = group.Id
	}

	result := make([]uuid.UUID, 0, len(names))
	for _, name := range names {
		id, ok := byName[name]
		if !ok {
			return nil, fmt.Errorf("pm group %q not found", name)
		}
		result = append(result, id)
	}

	return result, nil
}
