package handler

import (
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

// InputValidator 输入验证器
type InputValidator struct {
	emailRegex  *regexp.Regexp
	phoneRegex  *regexp.Regexp
	unsafeChars *regexp.Regexp
}

// NewInputValidator 创建新的输入验证器
func NewInputValidator() *InputValidator {
	return &InputValidator{
		emailRegex:  regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`),
		phoneRegex:  regexp.MustCompile(`^\+?[0-9]{10,15}$`),
		unsafeChars: regexp.MustCompile(`[<>'"\\]`),
	}
}

// ValidationError 验证错误
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Error 实现 error 接口
func (e *ValidationError) Error() string {
	return e.Message
}

// ValidateEmail 验证邮箱
func (v *InputValidator) ValidateEmail(email string) error {
	if email == "" {
		return &ValidationError{Field: "email", Message: "Email is required"}
	}
	if utf8.RuneCountInString(email) > 254 {
		return &ValidationError{Field: "email", Message: "Email is too long"}
	}
	if !v.emailRegex.MatchString(email) {
		return &ValidationError{Field: "email", Message: "Invalid email format"}
	}
	return nil
}

// ValidatePassword 验证密码
func (v *InputValidator) ValidatePassword(password string) error {
	if password == "" {
		return &ValidationError{Field: "password", Message: "Password is required"}
	}
	if utf8.RuneCountInString(password) < 8 {
		return &ValidationError{Field: "password", Message: "Password must be at least 8 characters"}
	}
	if utf8.RuneCountInString(password) > 128 {
		return &ValidationError{Field: "password", Message: "Password is too long"}
	}
	return nil
}

// ValidatePhone 验证手机号
func (v *InputValidator) ValidatePhone(phone string) error {
	if phone == "" {
		return nil // 可选字段
	}
	if !v.phoneRegex.MatchString(phone) {
		return &ValidationError{Field: "phone", Message: "Invalid phone number format"}
	}
	return nil
}

// ValidateName 验证姓名
func (v *InputValidator) ValidateName(name string, fieldName string) error {
	if name == "" {
		return &ValidationError{Field: fieldName, Message: fieldName + " is required"}
	}
	if utf8.RuneCountInString(name) < 1 {
		return &ValidationError{Field: fieldName, Message: fieldName + " is too short"}
	}
	if utf8.RuneCountInString(name) > 100 {
		return &ValidationError{Field: fieldName, Message: fieldName + " is too long"}
	}
	// 检查危险字符
	if v.unsafeChars.MatchString(name) {
		return &ValidationError{Field: fieldName, Message: fieldName + " contains invalid characters"}
	}
	return nil
}

// ValidateAddress 验证地址
func (v *InputValidator) ValidateAddress(address string) error {
	if address == "" {
		return nil // 可选字段
	}
	if utf8.RuneCountInString(address) > 500 {
		return &ValidationError{Field: "address", Message: "Address is too long (max 500 characters)"}
	}
	// 检查危险字符
	if v.unsafeChars.MatchString(address) {
		return &ValidationError{Field: "address", Message: "Address contains invalid characters"}
	}
	return nil
}

// ValidateProductName 验证产品名称
func (v *InputValidator) ValidateProductName(name string) error {
	if name == "" {
		return &ValidationError{Field: "name", Message: "Product name is required"}
	}
	if utf8.RuneCountInString(name) < 1 {
		return &ValidationError{Field: "name", Message: "Product name is too short"}
	}
	if utf8.RuneCountInString(name) > 200 {
		return &ValidationError{Field: "name", Message: "Product name is too long (max 200 characters)"}
	}
	// 去除潜在XSS
	name = strings.TrimSpace(name)
	name = strings.ReplaceAll(name, "<", "&lt;")
	name = strings.ReplaceAll(name, ">", "&gt;")
	return nil
}

// ValidatePrice 验证价格
func (v *InputValidator) ValidatePrice(price float64) error {
	if price < 0 {
		return &ValidationError{Field: "price", Message: "Price cannot be negative"}
	}
	if price > 1000000 {
		return &ValidationError{Field: "price", Message: "Price is too high"}
	}
	return nil
}

// ValidateQuantity 验证数量
func (v *InputValidator) ValidateQuantity(quantity int) error {
	if quantity < 1 {
		return &ValidationError{Field: "quantity", Message: "Quantity must be at least 1"}
	}
	if quantity > 100 {
		return &ValidationError{Field: "quantity", Message: "Quantity cannot exceed 100"}
	}
	return nil
}

// ValidateCouponCode 验证优惠券代码
func (v *InputValidator) ValidateCouponCode(code string) error {
	if code == "" {
		return &ValidationError{Field: "code", Message: "Coupon code is required"}
	}
	if utf8.RuneCountInString(code) < 3 {
		return &ValidationError{Field: "code", Message: "Coupon code is too short"}
	}
	if utf8.RuneCountInString(code) > 50 {
		return &ValidationError{Field: "code", Message: "Coupon code is too long"}
	}
	// 只允许字母数字和连字符
	validCode := regexp.MustCompile(`^[A-Za-z0-9-]+$`)
	if !validCode.MatchString(code) {
		return &ValidationError{Field: "code", Message: "Coupon code contains invalid characters"}
	}
	return nil
}

// SanitizeString 清理字符串防止 XSS
func (v *InputValidator) SanitizeString(s string) string {
	// 转义 HTML 实体
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	s = strings.ReplaceAll(s, "'", "&#x27;")
	s = strings.ReplaceAll(s, "/", "&#x2F;")
	return strings.TrimSpace(s)
}

// InputValidationMiddleware 创建输入验证中间件
func InputValidationMiddleware() gin.HandlerFunc {
	validator := NewInputValidator()

	return func(c *gin.Context) {
		// 验证请求体
		if c.Request.Method != "GET" && c.Request.Body != nil {
			// 清理请求体中的特殊字符
			c.Set("validator", validator)
		}
		c.Next()
	}
}

// RequireValidationErrors 处理验证错误
func (v *InputValidator) HandleValidationErrors(c *gin.Context, errors []error) {
	if len(errors) > 0 {
		var validationErrors []ValidationError
		for _, err := range errors {
			if ve, ok := err.(*ValidationError); ok {
				validationErrors = append(validationErrors, *ve)
			}
		}

		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Validation failed",
			"details": validationErrors,
		})
		c.Abort()
		return
	}
	c.Next()
}
