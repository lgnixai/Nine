package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/llamacto/llama-gin-kit/app/rss"
	"github.com/llamacto/llama-gin-kit/pkg/database"
)

// RSSRoutes sets up rss-related routes
func RSSRoutes(router *gin.RouterGroup) {
	// Initialize dependencies
	repo := rss.NewRepository(database.DB)
	svc := rss.NewService(repo)
	handler := rss.NewHandler(svc)

	group := router.Group("/rss")
	{
		group.GET("/feeds", handler.ListFeeds)
		group.POST("/feeds", handler.CreateFeed)
		group.GET("/feeds/:id", handler.GetFeed)
		group.PUT("/feeds", handler.UpdateFeed)
		group.DELETE("/feeds/:id", handler.DeleteFeed)
		group.GET("/feeds/:id/items", handler.ListItems)
	}
}
