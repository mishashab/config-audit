package controller

import (
	"config-audit/app/internal/models"
	"config-audit/app/internal/services"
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
	router.POST("/check-file-config", cc.CheckConfig)
	router.POST("/check-config", cc.CheckFileConfig)
}

// CheckConfig godoc
// @Summary Check config from text
// @Tags config
// @Accept plain
// @Produce json
// @Param config body string true "Raw config text"
// @Success 200 {object} models.CheckResponse
// @Failure 400 {object} gin.H
// @Failure 500 {object} gin.H
// @Router /check-config [post]
func (cc *ConfigCheckCtrl) CheckConfig(c *gin.Context) {
	data, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot read body"})
		return
	}

	cc.handleAudit(c, string(data))
}

// CheckFileConfig godoc
// @Summary Check config from file
// @Tags config
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "Config file"
// @Success 200 {object} models.CheckResponse
// @Failure 400 {object} gin.H
// @Failure 500 {object} gin.H
// @Router /check-file-config [post]
func (cc *ConfigCheckCtrl) CheckFileConfig(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	f, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot open file"})
		return
	}
	defer f.Close()

	buf := make([]byte, file.Size)
	if _, err := f.Read(buf); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot read file"})
		return
	}

	cc.handleAudit(c, string(buf))
}

func (cc *ConfigCheckCtrl) handleAudit(c *gin.Context, config string) {
	issues, err := cc.serv.Audit(c.Request.Context(), config, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp := models.CheckResponse{
		Issues: issues,
		Ok:     len(issues) == 0,
	}

	c.JSON(http.StatusOK, resp)
}
