package utils

import (
	"base-go/internal/pkg/common"
	"base-go/internal/pkg/model"
	"fmt"

	"github.com/gin-gonic/gin"
)

func GetCurrentUserFromGinContext(c *gin.Context) (*model.User, error) {
	user := c.MustGet(string(common.CurrentUser)).(*model.User)
	if user == nil {
		return nil, fmt.Errorf("could not get current user")
	}

	return user, nil
}
