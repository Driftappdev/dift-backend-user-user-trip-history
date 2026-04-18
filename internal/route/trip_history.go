package route

import (
	httpadapter "dift_userinfo_go/user-trip-history/internal/adapter/http"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterTripHistoryRoutes(
	r *gin.Engine,
	handler *httpadapter.TripHistoryHandler,
) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/users/:user_id/trips", handler.GetUserTrips)
}
