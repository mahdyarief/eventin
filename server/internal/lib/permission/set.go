package permission

import (
	"slices"

	"github.com/google/uuid"
)

// Set is a set of permission keys. The zero value is an empty set.
type Set map[string]struct{}

// NewSet builds a set from keys.
func NewSet(keys ...string) Set {
	s := make(Set, len(keys))
	for _, k := range keys {
		s[k] = struct{}{}
	}
	return s
}

// Has reports whether key is in the set.
func (s Set) Has(key string) bool {
	_, ok := s[key]
	return ok
}

// Keys returns the keys in sorted order.
func (s Set) Keys() []string {
	keys := make([]string, 0, len(s))
	for k := range s {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// Access is what a user may do globally, as loaded from its role.
type Access struct {
	UserID      uuid.UUID
	RoleID      uuid.UUID
	RoleKey     string
	RoleName    string
	IsSuperuser bool
	Disabled    bool
	Perms       Set
}

// Has reports whether the user holds key globally; a superuser holds all.
func (a Access) Has(key string) bool {
	return a.IsSuperuser || a.Perms.Has(key)
}

// HasAll reports whether the user holds every key.
func (a Access) HasAll(keys ...string) bool {
	for _, k := range keys {
		if !a.Has(k) {
			return false
		}
	}
	return true
}

// Keys lists the user's global permissions; a superuser gets the catalog.
func (a Access) Keys() []string {
	if a.IsSuperuser {
		return NewSet(AllKeys()...).Keys()
	}
	return a.Perms.Keys()
}
