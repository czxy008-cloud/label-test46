package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/messagequeue/mq-service/pkg/auth"
	"github.com/messagequeue/mq-service/pkg/utils"
)

// AdminAuth 管理员认证中间件
func AdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := auth.ExtractToken(c.GetHeader("Authorization"))
		if token == "" {
			utils.UnauthorizedResponse(c, "Authorization header is required")
			c.Abort()
			return
		}

		validator := auth.GetInstance()
		if !validator.ValidateAdminToken(token) {
			utils.UnauthorizedResponse(c, "Invalid admin token")
			c.Abort()
			return
		}

		c.Set("is_admin", true)
		c.Next()
	}
}

// SubscriberAuth 订阅者认证中间件
func SubscriberAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := auth.ExtractToken(c.GetHeader("Authorization"))
		if token == "" {
			utils.UnauthorizedResponse(c, "Authorization header is required")
			c.Abort()
			return
		}

		validator := auth.GetInstance()
		if !validator.ValidateToken(token) {
			utils.UnauthorizedResponse(c, "Invalid token")
			c.Abort()
			return
		}

		c.Set("token", token)
		c.Next()
	}
}
