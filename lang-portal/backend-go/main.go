package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"lang-portal/internal/db"
	"lang-portal/internal/handlers"
	"lang-portal/internal/service"
)

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// setupRouter wires all JSON API routes onto a Gin engine.
func setupRouter(database *sql.DB, migrationsDir, seedsDir string) *gin.Engine {
	r := gin.Default()
	r.HandleMethodNotAllowed = true
	r.Use(corsMiddleware())
	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "route not found"})
	})
	r.NoMethod(func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, gin.H{"error": "method not allowed"})
	})

	svc := service.New(database, migrationsDir, seedsDir)
	h := handlers.New(svc)

	// Compatibility aliases matching Frontend-Techenical-Spaces.md
	r.GET("/dashboard/last_study_session", h.GetLastStudySession)
	r.GET("/dashboard/study-progress", h.GetStudyProgress)
	r.GET("/dashboard/quick-stats", h.GetQuickStats)

	api := r.Group("/api")
	{
		// Dashboard
		api.GET("/dashboard/last_study_session", h.GetLastStudySession)
		api.GET("/dashboard/study_progress", h.GetStudyProgress)
		api.GET("/dashboard/quick_stats", h.GetQuickStats)

		// Study Activities
		api.GET("/study_activities", h.GetStudyActivities)
		api.GET("/study_activities/:id", h.GetStudyActivityByID)
		api.GET("/study_activities/:id/study_sessions", h.GetStudyActivityStudySessions)
		api.POST("/study_activities", h.LaunchStudyActivity)
		api.PUT("/study_activities/:id", h.UpdateStudyActivity)
		api.DELETE("/study_activities/:id", h.DeleteStudyActivity)

		// Words
		api.GET("/words", h.GetWords)
		api.GET("/words/:id", h.GetWordByID)
		api.POST("/words", h.CreateWord)
		api.PUT("/words/:id", h.UpdateWord)
		api.DELETE("/words/:id", h.DeleteWord)

		// Groups
		api.GET("/groups", h.GetGroups)
		api.GET("/groups/:id", h.GetGroupByID)
		api.GET("/groups/:id/words", h.GetGroupWords)
		api.GET("/groups/:id/study_sessions", h.GetGroupStudySessions)
		api.POST("/groups", h.CreateGroup)
		api.PUT("/groups/:id", h.UpdateGroup)
		api.DELETE("/groups/:id", h.DeleteGroup)

		// Study Sessions & Reviews
		api.GET("/study_sessions", h.GetStudySessions)
		api.GET("/study_sessions/:id", h.GetStudySessionByID)
		api.GET("/study_sessions/:id/words", h.GetStudySessionWords)
		api.GET("/study-sessions/:id", h.GetStudySessionByID)
		api.GET("/study-sessions/:id/words", h.GetStudySessionWords)
		api.POST("/study_sessions", h.CreateStudySession)
		api.POST("/study_sessions/:id/activities", h.CreateSessionActivity)
		api.POST("/study_sessions/:id/words/:word_id/review", h.CreateWordReview)
		api.POST("/study_sessions/:id/activities/:activity_id/reviews", h.CreateActivityWordReview)

		// Settings & Resets
		api.POST("/reset_history", h.ResetHistory)
		api.POST("/full_reset", h.FullReset)
	}

	return r
}

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = db.DefaultDBPath
	}

	database, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer database.Close()

	if err := db.Migrate(database, db.DefaultMigrationsDir); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	router := setupRouter(database, db.DefaultMigrationsDir, db.DefaultSeedsDir)
	log.Printf("lang-portal backend listening on :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
