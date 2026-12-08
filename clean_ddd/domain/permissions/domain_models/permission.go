package domain_models

import "strings"

// Permission represents an action on a resource: "resource:action"
// e.g., "invoice:read", "invoice:write", "user:delete"
type Permission string

func NewPermission(resource, action string) Permission {
	return Permission(strings.ToLower(resource) + ":" + strings.ToLower(action))
}

func (p Permission) Resource() string {
	parts := strings.SplitN(string(p), ":", 2)
	return parts[0]
}

func (p Permission) Action() string {
	parts := strings.SplitN(string(p), ":", 2)
	if len(parts) < 2 {
		return ""
	}
	return parts[1]
}

func (p Permission) String() string { return string(p) }
