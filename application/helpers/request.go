package helpers

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func GetAuthenticatedUserID(c *gin.Context) (uuid.UUID, error) {
	value, exists := c.Get("user_id")

	if !exists {
		return uuid.Nil, errors.New("unauthenticated")
	}

	switch id := value.(type) {
	case uuid.UUID:
		if id == uuid.Nil {
			return uuid.Nil, errors.New("invalid user ID")
		}

		return id, nil

	case string:
		parsedID, err := uuid.Parse(id)

		if err != nil || parsedID == uuid.Nil {
			return uuid.Nil, errors.New("invalid user ID")
		}

		return parsedID, nil

	default:
		return uuid.Nil, errors.New("invalid user ID")
	}
}

func GetUUIDParam(
	c *gin.Context,
	name string,
) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))

	if err != nil || id == uuid.Nil {
		ErrorResponse(
			c,
			http.StatusBadRequest,
			"Invalid ID",
			nil,
		)

		return uuid.Nil, false
	}

	return id, true
}

func IsValidHTTPURL(value string) bool {
	parsed, err := url.Parse(strings.TrimSpace(value))

	if err != nil {
		return false
	}

	return parsed.Hostname() != "" &&
		parsed.User == nil &&
		(parsed.Scheme == "http" || parsed.Scheme == "https")
}

func NormalizePagination(page, limit int) (int, int) {
	if page <= 0 {
		page = 1
	}

	if limit <= 0 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	return page, limit
}
