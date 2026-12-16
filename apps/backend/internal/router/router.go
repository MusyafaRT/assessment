package router

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "assessment/backend/docs"
	"assessment/backend/internal/ai"
	"assessment/backend/internal/config"
	"assessment/backend/internal/crypto"
	"assessment/backend/internal/handler"
	"assessment/backend/internal/middleware"
	"assessment/backend/internal/rag"
	"assessment/backend/internal/repository"
	"assessment/backend/internal/service"
)

// New builds the HTTP router with all routes wired up.
// pool is injected so repository-backed handlers can access the database;
// cipher dipakai repo untuk enkripsi jawaban/kunci jawaban.
func New(cfg *config.Config, pool *pgxpool.Pool, cipher *crypto.Cipher) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	// Swagger endpoint
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	health := handler.NewHealthHandler()

	// ===== Repository =====
	userRepo := repository.NewUserRepository(pool)
	courseRepo := repository.NewCourseRepository(pool)
	assessmentRepo := repository.NewAssessmentRepository(pool)
	sectionRepo := repository.NewSectionRepository(pool)
	questionRepo := repository.NewQuestionRepository(pool, cipher)
	choiceRepo := repository.NewChoiceRepository(pool)
	attemptRepo := repository.NewAttemptRepository(pool, cipher)
	ragRepo := repository.NewRagRepository(pool)

	// ===== RAG Core =====
	chunker, err := rag.NewChunker(cfg.RagChunkSize, cfg.RagChunkOverlap)
	if err != nil {
		panic(err)
	}
	embedder := rag.NewJinaEmbedder(cfg.JinaAPIKey, cfg.JinaBaseURL, cfg.JinaModel, cfg.JinaDimensions, nil)
	var aiClient ai.Client
	if strings.EqualFold(cfg.LLMProvider, "litellm") {
		aiClient = ai.NewLiteLLMClient(
			cfg.LiteLLMAPIKey,
			cfg.LiteLLMBaseURL,
			cfg.LiteLLMModel,
			cfg.LiteLLMMaxTokens,
			&http.Client{Timeout: cfg.LiteLLMTimeout},
		)
	} else {
		aiClient = ai.NewOpenRouterClient(
			cfg.OpenRouterAPIKey,
			cfg.OpenRouterBaseURL,
			cfg.OpenRouterModel,
			cfg.OpenRouterSiteURL,
			cfg.OpenRouterAppName,
			cfg.OpenRouterMaxTokens,
			&http.Client{Timeout: cfg.OpenRouterTimeout},
		)
	}

	// ===== Service =====
	userService := service.NewUserService(userRepo)
	courseService := service.NewCourseService(courseRepo)
	assessmentService := service.NewAssessmentService(assessmentRepo)
	sectionService := service.NewSectionService(sectionRepo, assessmentRepo)
	questionService := service.NewQuestionService(questionRepo, sectionRepo, assessmentRepo)
	choiceService := service.NewChoiceService(choiceRepo, assessmentRepo)
	attemptService := service.NewAttemptService(attemptRepo, assessmentRepo)
	ragService := service.NewRagService(ragRepo, embedder, chunker)
	generatorService := service.NewGeneratorService(
		assessmentRepo, sectionRepo, questionRepo, choiceRepo, ragService, aiClient,
	)

	// ===== Handler =====
	userHandler := handler.NewUserHandler(userService, cfg)
	courseHandler := handler.NewCourseHandler(courseService, userRepo.FindRole)
	assessmentHandler := handler.NewAssessmentHandler(assessmentService, userRepo.FindRole)
	sectionHandler := handler.NewSectionHandler(sectionService)
	questionHandler := handler.NewQuestionHandler(questionService)
	choiceHandler := handler.NewChoiceHandler(choiceService)
	attemptHandler := handler.NewAttemptHandler(attemptService)
	ragHandler := handler.NewRagHandler(ragService)
	generatorHandler := handler.NewGeneratorHandler(generatorService)

	auth := middleware.Auth([]byte(cfg.JWTSecret))
	// Penulisan soal/ujian hanya untuk instructor/admin (users.role).
	instructorOnly := middleware.RequireRole(userRepo.FindRole, "instructor", "admin")

	api := r.Group("/api")
	{
		api.GET("/health", health.Health)

		authGroup := api.Group("/auth")
		{
			authGroup.POST("/register", userHandler.Register)
			authGroup.POST("/login", userHandler.Login)
		}

		usersGroup := api.Group("/users", auth)
		{
			usersGroup.GET("", instructorOnly, userHandler.List)
			usersGroup.GET("/me", userHandler.Me)
		}

		// ===== Courses (read: semua user login, write: instructor/admin) =====
		coursesRead := api.Group("/courses", auth)
		{
			coursesRead.GET("", courseHandler.List)
			coursesRead.GET("/:id", courseHandler.Get)
			coursesRead.GET("/:id/users", courseHandler.ListUsers)
			coursesRead.GET("/:id/users/:userId", courseHandler.GetUser)
		}
		courses := api.Group("/courses", auth, instructorOnly)
		{
			courses.POST("", courseHandler.Create)
			courses.PATCH("/:id", courseHandler.Update)
			courses.DELETE("/:id", courseHandler.Delete)
			courses.POST("/:id/users", courseHandler.AddUser)
			courses.DELETE("/:id/users/:userId", courseHandler.RemoveUser)
		}

		// ===== Assessments (read: semua user login [non-instructor hanya published], write: instructor/admin) =====
		assessmentsRead := api.Group("/assessments", auth)
		{
			assessmentsRead.GET("", assessmentHandler.List)
			assessmentsRead.GET("/:id", assessmentHandler.Get)
		}
		assessments := api.Group("/assessments", auth, instructorOnly)
		{
			assessments.POST("", assessmentHandler.Create)
			assessments.POST("/generate", generatorHandler.Generate)
			assessments.PATCH("/:id", assessmentHandler.Update)
			assessments.DELETE("/:id", assessmentHandler.Delete)
			assessments.POST("/:id/publish", assessmentHandler.Publish)
			assessments.POST("/:id/new-version", assessmentHandler.NewVersion)
			assessments.GET("/:id/attempts", attemptHandler.ListByAssessment)

			assessments.POST("/:id/sections", sectionHandler.Create)
			assessments.GET("/:id/sections", sectionHandler.List)
		}

		sections := api.Group("/sections", auth, instructorOnly)
		{
			sections.GET("/:id", sectionHandler.Get)
			sections.PATCH("/:id", sectionHandler.Update)
			sections.DELETE("/:id", sectionHandler.Delete)

			sections.POST("/:id/questions", questionHandler.Create)
			sections.GET("/:id/questions", questionHandler.List)
		}

		questions := api.Group("/questions", auth, instructorOnly)
		{
			questions.GET("/:id", questionHandler.Get)
			questions.PATCH("/:id", questionHandler.Update)
			questions.DELETE("/:id", questionHandler.Delete)

			questions.POST("/:id/choices", choiceHandler.Create)
			questions.GET("/:id/choices", choiceHandler.List)
		}

		choices := api.Group("/choices", auth, instructorOnly)
		{
			choices.GET("/:id", choiceHandler.Get)
			choices.PATCH("/:id", choiceHandler.Update)
			choices.DELETE("/:id", choiceHandler.Delete)
		}

		// ===== Pengerjaan (peserta, semua role) =====
		// Mulai attempt: path sama dengan punya instructor, tapi cukup auth
		// biasa (peserta boleh akses); nama param sengaja sama (:id).
		startGroup := api.Group("/assessments", auth)
		{
			startGroup.POST("/:id/attempts", attemptHandler.Start)
		}

		attempts := api.Group("/attempts", auth)
		{
			attempts.GET("", attemptHandler.ListMine)
			attempts.GET("/:id", attemptHandler.Get)
			attempts.PUT("/:id/answers", attemptHandler.SaveAnswer)
			attempts.POST("/:id/submit", attemptHandler.Submit)
		}

		// ===== Penilaian manual (instructor/admin) =====
		grading := api.Group("/attempts", auth, instructorOnly)
		{
			grading.GET("/:id/full", attemptHandler.GetFull)
			grading.POST("/:id/answers/:answerId/grade", attemptHandler.Grade)
		}

		// ===== RAG Documents & Semantic Search =====
		ragRead := api.Group("/rag", auth)
		{
			ragRead.GET("/documents", ragHandler.List)
			ragRead.GET("/documents/:id", ragHandler.Get)
			ragRead.POST("/search", ragHandler.Search)
		}
		ragWrite := api.Group("/rag", auth, instructorOnly)
		{
			ragWrite.POST("/documents", ragHandler.Upload)
			ragWrite.POST("/documents/text", ragHandler.CreateText)
			ragWrite.POST("/documents/:id/reindex", ragHandler.Reindex)
			ragWrite.DELETE("/documents/:id", ragHandler.Delete)
		}
	}

	return r
}
