package tenant

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type PrincipalResolver func(*gin.Context) (Principal, error)

// TenantMiddleware 应放在有莱现有 JWT/Redis 会话认证中间件之后。
// resolver 必须从已验证的服务端身份中取值，不能读取 X-Tenant-ID 或 query/body。
func TenantMiddleware(resolve PrincipalResolver) gin.HandlerFunc {
	return func(c *gin.Context) {
		if resolve == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "身份解析器未配置"})
			return
		}
		p, err := resolve(c)
		if err != nil || p.UserID == 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未认证或会话无效"})
			return
		}
		if p.Scope == ScopeTenant && p.TenantID == 0 {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 403, "message": "租户身份无效"})
			return
		}
		if p.Scope != ScopeTenant && p.Scope != ScopePlatform {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 403, "message": "身份范围无效"})
			return
		}

		ctx := WithPrincipal(c.Request.Context(), p)
		c.Request = c.Request.WithContext(ctx)
		c.Set("tenantPrincipal", p)
		c.Next()
	}
}

func RequirePlatform() gin.HandlerFunc {
	return func(c *gin.Context) {
		p, ok := PrincipalFromContext(c.Request.Context())
		if !ok || p.Scope != ScopePlatform {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 403, "message": "需要平台管理员权限"})
			return
		}
		c.Next()
	}
}

func RequireTenant() gin.HandlerFunc {
	return func(c *gin.Context) {
		p, ok := PrincipalFromContext(c.Request.Context())
		if !ok || p.Scope != ScopeTenant || p.TenantID == 0 {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 403, "message": "需要租户身份"})
			return
		}
		c.Next()
	}
}
