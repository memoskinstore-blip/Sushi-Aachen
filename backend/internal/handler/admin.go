package handler

import (
	"net/http"
	"sushi-backend/internal/model"
	"sushi-backend/internal/repository"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AdminHandler 管理员处理器
type AdminHandler struct {
	adminRepo *repository.AdminRepository
	jwtSecret []byte
}

// NewAdminHandler 创建管理员处理器
func NewAdminHandler(adminRepo *repository.AdminRepository, jwtSecret string) *AdminHandler {
	return &AdminHandler{
		adminRepo: adminRepo,
		jwtSecret: []byte(jwtSecret),
	}
}

// Login 管理员登录
// POST /api/admin/login
func (h *AdminHandler) Login(c *gin.Context) {
	var req model.AdminLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	admin := h.adminRepo.FindByUsername(req.Username)
	if admin == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	if !h.adminRepo.ValidatePassword(admin, req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	// 更新最后登录时间
	h.adminRepo.UpdateLastLogin(admin.ID)

	// 生成 JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"admin_id":  admin.ID,
		"username":  admin.Username,
		"role":      admin.Role,
		"exp":       time.Now().Add(8 * time.Hour).Unix(),
		"iat":       time.Now().Unix(),
	})

	tokenString, err := token.SignedString(h.jwtSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, model.AdminLoginResponse{
		Token: tokenString,
		Admin: *admin,
	})
}

// GetProfile 获取管理员信息
// GET /api/admin/profile
func (h *AdminHandler) GetProfile(c *gin.Context) {
	adminID := c.GetString("admin_id")
	admin := h.adminRepo.FindByID(adminID)
	if admin == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "admin not found"})
		return
	}
	c.JSON(http.StatusOK, admin)
}

// List 获取管理员列表
// GET /api/admin/admins
func (h *AdminHandler) List(c *gin.Context) {
	admins, _ := h.adminRepo.List()
	c.JSON(http.StatusOK, gin.H{"admins": admins})
}

// AdminAuthMiddleware 管理员认证中间件
func AdminAuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "no authorization header"})
			return
		}

		tokenString := authHeader
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			tokenString = authHeader[7:]
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
			return
		}

		c.Set("admin_id", claims["admin_id"])
		c.Set("username", claims["username"])
		c.Set("role", claims["role"])
		c.Next()
	}
}

// RoleAuthMiddleware 角色认证中间件
func RoleAuthMiddleware(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("role")
		for _, r := range allowedRoles {
			if role == r {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
	}
}
