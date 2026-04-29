package http

import (
	"net/http"
	"strconv"

	port "dift_userinfo_go/user-trip-history/internal/interface/http"

	"github.com/gin-gonic/gin"
)

type TripHistoryHandler struct {
	query port.TripHistoryQueryPort
}

func NewTripHistoryHandler(
	query port.TripHistoryQueryPort,
) *TripHistoryHandler {
	return &TripHistoryHandler{query: query}
}

func (h *TripHistoryHandler) GetUserTrips(c *gin.Context) {

	userID := c.Param("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	// ---- limit ----
	limitStr := c.DefaultQuery("limit", "20")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 20
	}
	if limit > 100 { // ป้องกันยิงหนัก
		limit = 100
	}

	// ---- offset ----
	offsetStr := c.DefaultQuery("offset", "0")
	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	trips, err := h.query.GetUserTrips(
		c.Request.Context(),
		userID,
		int32(limit),
		int32(offset),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to fetch trip history",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id": userID,
		"limit":   limit,
		"offset":  offset,
		"items":   trips,
	})
}
