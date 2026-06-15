package controller

import (
	"config-audit/app/internal/models"
	"config-audit/app/internal/services"
	httppkg "config-audit/app/pkg/http"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ConfigCheckCtrl struct {
	serv services.IConfigCheckService
}

func NewConfigCheckCtrl(serv services.IConfigCheckService) *ConfigCheckCtrl {
	return &ConfigCheckCtrl{
		serv: serv,
	}
}

func (cc *ConfigCheckCtrl) Register(router *gin.RouterGroup) {
	router.POST("/check-file-config", cc.CheckFileConfig)
	router.POST("/check-config", cc.CheckConfig)
}

// CheckConfig godoc
// @Summary Check config from text
// @Tags config
// @Accept json
// @Produce json
// @Param Request body models.CheckConfigRequest true "Request"
// @Success 200 {object} models.CheckResponse
// @Failure 400 {object} httppkg.ErrorResponse
// @Failure 500 {object} httppkg.ErrorResponse
// @Router /check-config [post]
func (cc *ConfigCheckCtrl) CheckConfig(c *gin.Context) {
	var req models.CheckConfigRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, httppkg.ErrorResponse{
			Code:    "BAD_REQUEST",
			Message: "invalid request",
		})
		return
	}

	cc.handleAudit(c, req.Config)
}

// CheckFileConfig godoc
// @Summary Check config from file
// @Tags config
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "Config file"
// @Success 200 {object} models.CheckResponse
// @Failure 400 {object} httppkg.ErrorResponse
// @Failure 500 {object} httppkg.ErrorResponse
// @Router /check-file-config [post]
func (cc *ConfigCheckCtrl) CheckFileConfig(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, httppkg.ErrorResponse{
			Code:    "BAD_REQUEST",
			Message: "File is required",
		})
		return
	}

	f, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, httppkg.ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "cannot open file",
		})
		return
	}
	defer f.Close()

	buf := make([]byte, file.Size)
	if _, err := f.Read(buf); err != nil {
		c.JSON(http.StatusInternalServerError, httppkg.ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "cannot read file",
		})
		return
	}

	cc.handleAudit(c, string(buf))
}

func (cc *ConfigCheckCtrl) handleAudit(c *gin.Context, config string) {
	issues, err := cc.serv.Audit(c.Request.Context(), config, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, httppkg.ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: fmt.Sprintf("audit error: %s", err.Error()),
		})
		return
	}

	resp := models.CheckResponse{
		Issues: issues,
		Ok:     len(issues) == 0,
	}

	c.JSON(http.StatusOK, resp)
}
