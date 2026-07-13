package httpx

import (
	"errors"
	"net/http"

	app_errors "github.com/Fitray/go_server_template/internal/errors"
	"github.com/gin-gonic/gin"
)

func ErrorResponse(c *gin.Context, err error) {
	c.Error(err)

	var appErr *app_errors.AppError
	if errors.As(err, &appErr) {
		c.JSON(appErr.GetStatusCode(), gin.H{
			"code":    appErr.GetCodeName(),
			"message": appErr.Error(),
		})
		return
	}

	c.JSON(http.StatusInternalServerError, gin.H{
		"code":    app_errors.InternalServerErr.Name,
		"message": err.Error(),
	})
}
