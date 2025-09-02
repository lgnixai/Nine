package extension

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/llamacto/llama-gin-kit/pkg/response"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Install(c *gin.Context) {
	var req InstallRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	ext, err := h.service.Install(req.Key, req.Name, req.Version, req.Source, req.Type)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, ext)
}

func (h *Handler) Enable(c *gin.Context) {
	key := c.Param("key")
	ext, err := h.service.Enable(key)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	response.Success(c, ext)
}

func (h *Handler) Disable(c *gin.Context) {
	key := c.Param("key")
	ext, err := h.service.Disable(key)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	response.Success(c, ext)
}

func (h *Handler) Uninstall(c *gin.Context) {
	key := c.Param("key")
	if err := h.service.Uninstall(key); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, gin.H{"message": "uninstalled"})
}

func (h *Handler) List(c *gin.Context) {
	exts, err := h.service.List()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, exts)
}

func (h *Handler) Get(c *gin.Context) {
	key := c.Param("key")
	ext, err := h.service.Get(key)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	response.Success(c, ext)
}
