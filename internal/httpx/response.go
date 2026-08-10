package httpx

import (
	"net/http"

	app_errors "github.com/Fitray/go_server_template/internal/errors"
	"github.com/gin-gonic/gin"
)

func ErrorResponse(c *gin.Context, err error) {
	c.Error(err)

	appErr := app_errors.FromError(err)

	c.JSON(appErr.GetStatusCode(), gin.H{
		"code":    appErr.GetCodeName(),
		"message": appErr.GetMessage(),
	})
}

func PanicResponse(c *gin.Context, err error) {
	c.AbortWithStatusJSON(
		http.StatusInternalServerError,
		gin.H{
			"code":    app_errors.InternalServerErr.Name,
			"message": err.Error(),
		},
	)
}
