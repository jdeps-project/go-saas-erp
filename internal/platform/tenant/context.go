package tenant

import (
	"context"
	"errors"
)

type contextKey string

const (
	principalKey contextKey = "tenant.principal"
	tenantIDKey  contextKey = "tenant.id"
)

const (
	ScopePlatform = "PLATFORM"
	ScopeTenant   = "TENANT"
)

var (
	ErrTenantContextMissing = errors.New("tenant context missing")
	ErrPlatformScopeDenied  = errors.New("platform identity cannot access tenant data without explicit tenant context")
	ErrInvalidTenant        = errors.New("invalid tenant")
)

type Principal struct {
	UserID    uint64
	TenantID  uint64
	Scope     string
	Username  string
}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey, p)
}

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey).(Principal)
	return p, ok
}

// WithTenant 用于平台内部经过授权、审计的定向租户操作；禁止直接暴露为普通 HTTP 参数。
func WithTenant(ctx context.Context, tenantID uint64) (context.Context, error) {
	if tenantID == 0 {
		return nil, ErrInvalidTenant
	}
	return context.WithValue(ctx, tenantIDKey, tenantID), nil
}

func TenantIDFromContext(ctx context.Context) (uint64, error) {
	if id, ok := ctx.Value(tenantIDKey).(uint64); ok && id > 0 {
		return id, nil
	}
	p, ok := PrincipalFromContext(ctx)
	if !ok {
		return 0, ErrTenantContextMissing
	}
	if p.Scope == ScopePlatform {
		return 0, ErrPlatformScopeDenied
	}
	if p.Scope != ScopeTenant || p.TenantID == 0 {
		return 0, ErrTenantContextMissing
	}
	return p.TenantID, nil
}
