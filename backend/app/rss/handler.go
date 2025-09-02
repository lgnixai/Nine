package rss

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/llamacto/llama-gin-kit/pkg/response"
)

type Handler interface {
	CreateFeed(c *gin.Context)
	GetFeed(c *gin.Context)
	ListFeeds(c *gin.Context)
	UpdateFeed(c *gin.Context)
	DeleteFeed(c *gin.Context)
	ListItems(c *gin.Context)
}

type handler struct{ svc Service }

func NewHandler(s Service) Handler { return &handler{svc: s} }

func (h *handler) CreateFeed(c *gin.Context) {
	var req CreateFeedRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request payload")
		return
	}
	feed := &Feed{Name: req.Name, URL: req.URL, SiteURL: req.SiteURL, Description: req.Description}
	if req.Enabled != nil {
		feed.Enabled = *req.Enabled
	}
	if err := h.svc.CreateFeed(c, feed); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, toFeedResponse(feed))
}

func (h *handler) UpdateFeed(c *gin.Context) {
	var req UpdateFeedRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request payload")
		return
	}
	feed := &Feed{ID: req.ID, Name: req.Name, URL: req.URL, SiteURL: req.SiteURL, Description: req.Description}
	if req.Enabled != nil {
		feed.Enabled = *req.Enabled
	}
	if err := h.svc.UpdateFeed(c, feed); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, toFeedResponse(feed))
}

func (h *handler) DeleteFeed(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.svc.DeleteFeed(c, uint(id)); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, nil)
}

func (h *handler) GetFeed(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	data, err := h.svc.GetFeed(c, uint(id))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	response.Success(c, toFeedResponse(data))
}

func (h *handler) ListFeeds(c *gin.Context) {
	data, err := h.svc.ListFeeds(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, toFeedListResponse(data))
}

func (h *handler) ListItems(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	data, err := h.svc.ListItems(c, uint(id), limit)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	resp := make([]ItemResponse, 0, len(data))
	for _, it := range data {
		published := ""
		if it.Published != nil {
			published = it.Published.Format("2006-01-02 15:04:05")
		}
		resp = append(resp, ItemResponse{ID: it.ID, FeedID: it.FeedID, Title: it.Title, Link: it.Link, Content: it.Content, Published: published})
	}
	response.Success(c, resp)
}
