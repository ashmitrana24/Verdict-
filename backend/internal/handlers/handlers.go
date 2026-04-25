package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/verdict/backend/internal/database"
	"github.com/verdict/backend/internal/models"
	"github.com/verdict/backend/internal/services"
)

type Handler struct {
	CFClient *services.CodeforcesClient
}

func NewHandler(cfClient *services.CodeforcesClient) *Handler {
	return &Handler{CFClient: cfClient}
}

// HealthCheck returns server status
func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Verdict API is running",
		"time":    time.Now().Format(time.RFC3339),
	})
}

// LinkHandle links/validates a Codeforces handle
func (h *Handler) LinkHandle(c *gin.Context) {
	var req struct {
		Handle string `json:"handle" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "handle is required"})
		return
	}

	// Fetch user info from CF
	userInfo, err := h.CFClient.GetUserInfo(req.Handle)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Codeforces handle: " + err.Error()})
		return
	}

	// Upsert user handle
	var user models.UserHandle
	result := database.DB.Where("cf_handle = ?", req.Handle).First(&user)

	if result.RowsAffected == 0 {
		user = models.UserHandle{
			CFHandle:  userInfo.Handle,
			CFRating:  userInfo.Rating,
			CFRank:    userInfo.Rank,
			CFAvatar:  userInfo.TitlePhoto,
			MaxRating: userInfo.MaxRating,
			MaxRank:   userInfo.MaxRank,
		}
		database.DB.Create(&user)
	} else {
		database.DB.Model(&user).Updates(models.UserHandle{
			CFRating:  userInfo.Rating,
			CFRank:    userInfo.Rank,
			CFAvatar:  userInfo.TitlePhoto,
			MaxRating: userInfo.MaxRating,
			MaxRank:   userInfo.MaxRank,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"user": user,
	})
}

// GetRoadmap returns all topics with problem counts
func (h *Handler) GetRoadmap(c *gin.Context) {
	handle := c.Query("handle")

	var topics []models.Topic
	database.DB.Order("\"order\" ASC").Find(&topics)

	response := []models.TopicWithProgress{}
	for _, topic := range topics {
		var totalProblems int64
		database.DB.Model(&models.Problem{}).Where("topic_id = ?", topic.ID).Count(&totalProblems)

		var solvedCount int64
		if handle != "" {
			database.DB.Model(&models.UserProgress{}).
				Joins("JOIN problems ON problems.id = user_progresses.problem_id").
				Where("user_progresses.cf_handle = ? AND problems.topic_id = ? AND user_progresses.status = ?", handle, topic.ID, "solved").
				Count(&solvedCount)
		}

		pct := 0
		if totalProblems > 0 {
			pct = int(solvedCount * 100 / totalProblems)
		}

		response = append(response, models.TopicWithProgress{
			Topic:         topic,
			TotalProblems: int(totalProblems),
			SolvedCount:   int(solvedCount),
			Percentage:    pct,
		})
	}

	c.JSON(http.StatusOK, gin.H{"topics": response})
}

// GetTopicProblems returns problems for a specific topic
func (h *Handler) GetTopicProblems(c *gin.Context) {
	slug := c.Param("slug")
	handle := c.Query("handle")

	var topic models.Topic
	if err := database.DB.Where("slug = ?", slug).First(&topic).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Topic not found"})
		return
	}

	var problems []models.Problem
	database.DB.Where("topic_id = ?", topic.ID).Order("\"order\" ASC").Find(&problems)

	type ProblemWithStatus struct {
		models.Problem
		Status  string `json:"status"`
		Verdict string `json:"userVerdict"`
	}

	result := []ProblemWithStatus{}
	for _, p := range problems {
		pws := ProblemWithStatus{Problem: p, Status: "todo"}
		if handle != "" {
			var progress models.UserProgress
			if database.DB.Where("cf_handle = ? AND problem_id = ?", handle, p.ID).First(&progress).RowsAffected > 0 {
				pws.Status = progress.Status
				pws.Verdict = progress.Verdict
			}
		}
		result = append(result, pws)
	}

	c.JSON(http.StatusOK, gin.H{
		"topic":    topic,
		"problems": result,
	})
}

// SyncProgress triggers a sync of CF submissions
func (h *Handler) SyncProgress(c *gin.Context) {
	var req struct {
		Handle string `json:"handle" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "handle is required"})
		return
	}

	if err := services.SyncUserProgress(h.CFClient, req.Handle); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Sync failed: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Progress synced successfully"})
}

// GetDashboard returns dashboard stats for a user
func (h *Handler) GetDashboard(c *gin.Context) {
	handle := c.Query("handle")
	if handle == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "handle query param required"})
		return
	}

	// Get user info
	var user models.UserHandle
	if err := database.DB.Where("cf_handle = ?", handle).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Handle not found. Please link your handle first."})
		return
	}

	// Total problems
	var totalProblems int64
	database.DB.Model(&models.Problem{}).Count(&totalProblems)

	// Solved count
	var totalSolved int64
	database.DB.Model(&models.UserProgress{}).Where("cf_handle = ? AND status = ?", handle, "solved").Count(&totalSolved)

	// Topic progress
	var topics []models.Topic
	database.DB.Order("\"order\" ASC").Find(&topics)

	var topicProgress []models.TopicWithProgress
	for _, topic := range topics {
		var tp int64
		database.DB.Model(&models.Problem{}).Where("topic_id = ?", topic.ID).Count(&tp)
		var sc int64
		database.DB.Model(&models.UserProgress{}).
			Joins("JOIN problems ON problems.id = user_progresses.problem_id").
			Where("user_progresses.cf_handle = ? AND problems.topic_id = ? AND user_progresses.status = ?", handle, topic.ID, "solved").
			Count(&sc)
		pct := 0
		if tp > 0 {
			pct = int(sc * 100 / tp)
		}
		topicProgress = append(topicProgress, models.TopicWithProgress{
			Topic: topic, TotalProblems: int(tp), SolvedCount: int(sc), Percentage: pct,
		})
	}

	// Recent solves
	var recentSolves []models.UserProgress
	database.DB.Where("cf_handle = ? AND status = ?", handle, "solved").
		Preload("Problem").
		Order("solved_at DESC").Limit(10).Find(&recentSolves)

	// Heatmap data (solved per day)
	heatmap := make(map[string]int)
	var allSolves []models.UserProgress
	database.DB.Where("cf_handle = ? AND status = ? AND solved_at IS NOT NULL", handle, "solved").Find(&allSolves)
	for _, s := range allSolves {
		if s.SolvedAt != nil {
			day := s.SolvedAt.Format("2006-01-02")
			heatmap[day]++
		}
	}

	stats := models.DashboardStats{
		CFHandle:      user.CFHandle,
		CFRating:      user.CFRating,
		CFRank:        user.CFRank,
		CFAvatar:      user.CFAvatar,
		MaxRating:     user.MaxRating,
		MaxRank:       user.MaxRank,
		TotalSolved:   int(totalSolved),
		TotalProblems: int(totalProblems),
		TopicProgress: topicProgress,
		RecentSolves:  recentSolves,
		HeatmapData:   heatmap,
	}

	c.JSON(http.StatusOK, stats)
}
