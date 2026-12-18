package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"lang-portal/internal/db"
	"lang-portal/internal/handlers"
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
	r.Use(corsMiddleware())

	h := handlers.New(database, migrationsDir, seedsDir)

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

		// Words
		api.GET("/words", h.GetWords)
		api.GET("/words/:id", h.GetWordByID)

		// Groups
		api.GET("/groups", h.GetGroups)
		api.GET("/groups/:id", h.GetGroupByID)
		api.GET("/groups/:id/words", h.GetGroupWords)
		api.GET("/groups/:id/study_sessions", h.GetGroupStudySessions)

		// Study Sessions & Reviews
		api.GET("/study_sessions", h.GetStudySessions)
		api.GET("/study_sessions/:id", h.GetStudySessionByID)
		api.GET("/study_sessions/:id/words", h.GetStudySessionWords)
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
