package handler

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"

	"bitlabProject/internal/apperrors"
)

func parseUintParam(c *gin.Context, param string) (uint, bool) {
	raw := c.Param(param)
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		_ = c.Error(apperrors.NewBadRequestError(fmt.Sprintf("invalid %s parameter", param), err))
		return 0, false
	}
	return uint(id), true
}

func parseOptionalUintQuery(c *gin.Context, key string) (*uint, bool) {
	raw := c.Query(key)
	if raw == "" {
		return nil, true
	}
	val, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || val == 0 {
		_ = c.Error(apperrors.NewBadRequestError(fmt.Sprintf("invalid %s query parameter", key), err))
		return nil, false
	}
	parsed := uint(val)
	return &parsed, true
}
