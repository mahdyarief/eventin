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
// When Scope is non-nil, the request runs under an API key restricted to Scope.
type Access struct {
	UserID      uuid.UUID
	RoleID      uuid.UUID
	RoleKey     string
	RoleName    string
	IsSuperuser bool
	Disabled    bool
	Perms       Set
	Scope       Set
	// ReachesAllEvents keeps the creator's reach on a key whose scope lacks
	// events.view, so an edit-only key reaches the events its creator does.
	ReachesAllEvents bool
}

// Restrict returns a copy of a limited to the intersection of a's current
// permissions and scopes. A superuser is expanded to the catalog first, and
// IsSuperuser is always cleared. A key that may edit drafts may also create
// them when its creator can.
func (a Access) Restrict(scopes []string) Access {
	allowed := NewSet(scopes...)
	if allowed.Has(EventsEdit) {
		allowed[EventsCreate] = struct{}{}
	}
	a.ReachesAllEvents = a.Has(EventsView)
	base := a.Perms
	if a.IsSuperuser {
		base = NewSet(AllKeys()...)
	}
	effective := make(Set)
	for k := range allowed {
		if base.Has(k) {
			effective[k] = struct{}{}
		}
	}
	a.IsSuperuser = false
	a.Perms = effective
	a.Scope = allowed
	return a
}

// InScope reports whether key is inside the API key's scope.
// Non-key access (Scope == nil) allows every key.
func (a Access) InScope(key string) bool {
	return a.Scope == nil || a.Scope.Has(key)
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
