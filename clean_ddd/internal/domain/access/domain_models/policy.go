package domain_models

import (
	"clean_ddd_module/internal/domain/access"
	permissions_dm "clean_ddd_module/internal/domain/permissions/domain_models"
)

// Rule is a functional predicate for additional business rules.
// Useful for ownership checks: "user can edit invoice only if owner".
type Rule func(ctx CheckContext) error

type CheckContext struct {
	UserID     string
	Permission permissions_dm.Permission
	Resource   map[string]any // e.g., {"owner_id": "...", "tenant_id": "..."}
}

// Policy combines permissions with extra domain rules.
type Policy struct {
	required permissions_dm.Permission
	rules    []Rule
}

func NewPolicy(required permissions_dm.Permission, rules ...Rule) Policy {
	return Policy{required: required, rules: rules}
}

// OwnershipRule: user must be owner of the resource.
func OwnershipRule(ownerKey string) Rule {
	return func(ctx CheckContext) error {
		owner, ok := ctx.Resource[ownerKey].(string)
		if !ok || owner != ctx.UserID {
			return access.ErrPermissionDenied
		}
		return nil
	}
}

// TenantRule: user must belong to the same tenant as resource.
func TenantRule(userTenant string) Rule {
	return func(ctx CheckContext) error {
		resTenant, _ := ctx.Resource["tenant_id"].(string)
		if resTenant != userTenant {
			return access.ErrPermissionDenied
		}
		return nil
	}
}
