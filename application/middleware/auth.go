package middleware

import (
	"net/http"
	"strings"

	"fms-workspace-api/application/helpers"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func AuthMiddleware(
	jwtManager *helpers.JWTManager,
) gin.HandlerFunc {

	return func(c *gin.Context) {

		authorization := c.GetHeader(
			"Authorization",
		)

		parts := strings.Fields(authorization)

		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") {

			helpers.ErrorResponse(
				c,
				http.StatusUnauthorized,
				"Access token is required",
				nil,
			)

			c.Abort()
			return
		}

		token := parts[1]

		claims, err := jwtManager.ValidateToken(
			token,
		)

		if err != nil {
			helpers.ErrorResponse(
				c,
				http.StatusUnauthorized,
				"Invalid or expired access token",
				nil,
			)

			c.Abort()
			return
		}

		userID, err := uuid.Parse(
			claims.Subject,
		)

		if err != nil {
			helpers.ErrorResponse(
				c,
				http.StatusUnauthorized,
				"Unauthorized",
				nil,
			)

			c.Abort()
			return
		}

		c.Set("user_id", userID)

		c.Next()
	}
}
