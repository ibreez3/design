package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"github.com/studio/design-server/internal/config"
	"github.com/studio/design-server/internal/handler"
	"github.com/studio/design-server/internal/middleware"
	"github.com/studio/design-server/internal/repository"
	"github.com/studio/design-server/internal/service"
	"github.com/studio/design-server/pkg/ai"
	"github.com/studio/design-server/pkg/sms"
	"github.com/studio/design-server/pkg/storage"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := repository.Connect(cfg.DBURL)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	defer db.Close()

	runMigrations(db)

	store, err := storage.NewLocalStorage(cfg.Storage.Path)
	if err != nil {
		log.Fatalf("failed to init storage: %v", err)
	}

	smsProvider := sms.New()

	var chatProvider ai.ChatProvider
	if cfg.AI.Chat.APIKey != "" {
		switch cfg.AI.Chat.Provider {
		case "deepseek":
			chatProvider = ai.NewDeepSeekProvider(
				cfg.AI.Chat.APIKey,
				cfg.AI.Chat.BaseURL,
				cfg.AI.Chat.Model,
			)
		case "dashscope":
			chatProvider = ai.NewDashScopeProvider(
				cfg.AI.Chat.APIKey,
				cfg.AI.Chat.BaseURL,
				cfg.AI.Chat.Model,
			)
		default:
			log.Printf("unknown chat provider: %s", cfg.AI.Chat.Provider)
		}
	}

	var imageProvider ai.ImageProvider
	if cfg.AI.Image.APIKey != "" {
		switch cfg.AI.Image.Provider {
		case "wanx":
			imageProvider = ai.NewWanxProvider(
				cfg.AI.Image.APIKey,
				cfg.AI.Image.BaseURL,
				cfg.AI.Image.Model,
			)
		default:
			log.Printf("unknown image provider: %s", cfg.AI.Image.Provider)
		}
	}

	userRepo := repository.NewUserRepo(db)
	floorPlanRepo := repository.NewFloorPlanRepo(db)
	convRepo := repository.NewConversationRepo(db)
	msgRepo := repository.NewMessageRepo(db)
	designRepo := repository.NewDesignRepo(db)

	floorPlanSvc := service.NewFloorPlanService(floorPlanRepo, store, chatProvider)
	convSvc := service.NewConversationService(convRepo, msgRepo, floorPlanRepo, chatProvider)
	designSvc := service.NewDesignService(designRepo, convRepo, floorPlanRepo, msgRepo, imageProvider)
	reportSvc := service.NewReportService(convSvc)

	h := handler.New(handler.Deps{
		FloorPlanSvc: floorPlanSvc,
		ConvSvc:      convSvc,
		DesignSvc:    designSvc,
		ReportSvc:    reportSvc,
		UserRepo:     userRepo,
		DesignRepo:   designRepo,
		Storage:      store,
		SMS:          smsProvider,
		Config:       cfg,
	})

	r := gin.Default()
	r.Static("/uploads", cfg.Storage.Path)

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))
	r.Use(middleware.Logger())

	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/send-code", h.SendCode)
			auth.POST("/login", h.Login)
		}

		protected := v1.Group("")
		protected.Use(middleware.Auth(cfg.JWTSecret))
		{
			fp := protected.Group("/floor-plans")
			{
				fp.POST("", h.UploadFloorPlan)
				fp.GET("/:id", h.GetFloorPlan)
				fp.PATCH("/:id", h.UpdateFloorPlan)
			}

			conv := protected.Group("/conversations")
			{
				conv.POST("", h.CreateConversation)
				conv.GET("/:id", h.GetConversation)
				conv.POST("/:id/messages", h.SendMessage)
				conv.POST("/:id/analysis", h.GetAnalysis)
			}

			dsgn := protected.Group("/designs")
			{
				dsgn.POST("/generate", h.GenerateDesign)
				dsgn.POST("/:id/regenerate", h.RegenerateDesign)
				dsgn.GET("/:id", h.GetDesign)
				dsgn.GET("", h.ListDesigns)
			}

			protected.GET("/designers", h.ListDesigners)
			protected.GET("/designers/:id", h.GetDesigner)
			protected.POST("/reports/:conversation_id", h.GenerateReport)
		}
	}

	distDir := filepath.Join("..", "web", "dist")
	r.NoRoute(func(c *gin.Context) {
		p := c.Request.URL.Path
		if strings.HasPrefix(p, "/assets/") {
			c.File(filepath.Join(distDir, p))
			return
		}
		c.File(filepath.Join(distDir, "index.html"))
	})

	log.Printf("server starting on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}

func runMigrations(db *sqlx.DB) {
	migrations := []string{
		`ALTER TABLE floor_plans ADD COLUMN IF NOT EXISTS raw_response TEXT`,
		`ALTER TABLE floor_plans ADD COLUMN IF NOT EXISTS confidence NUMERIC(3,2)`,
		`ALTER TABLE floor_plans ADD COLUMN IF NOT EXISTS parse_version INT DEFAULT 1`,
		`ALTER TABLE designs ADD COLUMN IF NOT EXISTS prompt TEXT`,
		`ALTER TABLE designs ADD COLUMN IF NOT EXISTS negative_prompt TEXT`,
		`ALTER TABLE designs ADD COLUMN IF NOT EXISTS seed BIGINT`,
		`ALTER TABLE designs ADD COLUMN IF NOT EXISTS parent_id BIGINT`,
		`ALTER TABLE designs ADD COLUMN IF NOT EXISTS feedback_struct JSONB`,
		`ALTER TABLE conversations ADD COLUMN IF NOT EXISTS requirement_slots JSONB`,
		`ALTER TABLE conversations ADD COLUMN IF NOT EXISTS design_brief JSONB`,
		`ALTER TABLE conversations ADD COLUMN IF NOT EXISTS brief_status VARCHAR(20) DEFAULT 'collecting'`,
	}

	for _, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			log.Printf("migration error (non-fatal): %v", err)
		}
	}
	log.Printf("migrations completed")
}

func init() {
	// Ensure relative paths resolve from the server directory
	if _, err := os.Stat("../web/dist/index.html"); os.IsNotExist(err) {
		os.Chdir(filepath.Dir(os.Args[0]))
	}
}
