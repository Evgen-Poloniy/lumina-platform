package middleware

import (
	errs "lumina-platform/pkg/errors"
	"net/http"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
)

func CasbinAuthzMiddleware(configPath string, policyPath string) (gin.HandlerFunc, error) {
	enforcer, err := casbin.NewEnforcer(configPath, policyPath)
	if err != nil {
		return nil, err
	}

	return func(c *gin.Context) {
		roles := c.MustGet("roles").([]string)

		obj := c.FullPath()
		method := c.Request.Method

		allowed := false

		for _, role := range roles {
			ok, _ := enforcer.Enforce(role, obj, method)
			if ok {
				allowed = true
				break
			}
		}

		if !allowed {
			c.Error(&errs.AppError{
				StatusCode: http.StatusForbidden,
				Code:       "FORBIDDEN",
				Message:    errs.ErrForbidden.Error(),
			})
			c.Abort()
			return
		}

		c.Next()

	}, nil
}
