package tenant

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct{ Repo *Repository }

type createTenantRequest struct {
	TenantCode   string `json:"tenantCode" binding:"required,max=64"`
	TenantName   string `json:"tenantName" binding:"required,max=128"`
	TenantType   string `json:"tenantType"`
	ContactName  string `json:"contactName"`
	ContactPhone string `json:"contactPhone"`
	Email        string `json:"email"`
	PlanID       *uint64 `json:"planId"`
	ExpireTime   *time.Time `json:"expireTime"`
}

type statusRequest struct {
	Status int8 `json:"status" binding:"oneof=0 1"`
}

func (h *Handler) Create(c *gin.Context) {
	var req createTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	kind := req.TenantType
	if kind == "" { kind = "LOGISTICS" }
	t := &Tenant{
		TenantCode: req.TenantCode, TenantName: req.TenantName, TenantType: kind,
		ContactName: req.ContactName, ContactPhone: req.ContactPhone, Email: req.Email,
		PlanID: req.PlanID, ExpireTime: req.ExpireTime, Status: 1,
	}
	if err := h.Repo.Create(c.Request.Context(), t); err != nil {
		c.JSON(http.StatusConflict, gin.H{"code": 409, "message": "创建租户失败", "detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": t})
}

func (h *Handler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	rows, total, err := h.Repo.List(c.Request.Context(), page, size, c.Query("keyword"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": gin.H{"list": rows, "total": total, "page": page, "pageSize": size}})
}

func (h *Handler) Detail(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil { c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "ID 无效"}); return }
	t, err := h.Repo.GetByID(c.Request.Context(), id)
	if err != nil {
		if err == gorm.ErrRecordNotFound { c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "租户不存在"}); return }
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": t})
}

func (h *Handler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil { c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "ID 无效"}); return }
	var req statusRequest
	if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()}); return }
	if err := h.Repo.UpdateStatus(c.Request.Context(), id, req.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()}); return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "操作成功"})
}

func RegisterRoutes(rg *gin.RouterGroup, db *gorm.DB, platformAuth gin.HandlerFunc) {
	h := &Handler{Repo: &Repository{DB: db}}
	g := rg.Group("/tenants")
	g.Use(platformAuth, RequirePlatform())
	g.POST("", h.Create)
	g.GET("", h.List)
	g.GET("/:id", h.Detail)
	g.PUT("/:id/status", h.UpdateStatus)
}
