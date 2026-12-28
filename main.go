package main

import (
	"log"
	"net"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"contactless-fingerprint-backend/internal/crypto"
	"contactless-fingerprint-backend/internal/db"
	"contactless-fingerprint-backend/internal/handler"
	"contactless-fingerprint-backend/internal/middleware"
	"contactless-fingerprint-backend/internal/repository"
	"contactless-fingerprint-backend/internal/service"
	"contactless-fingerprint-backend/internal/storage"
)

// getLocalIP finds the machine's local network IP address
// (the one other devices on the same WiFi can use to reach this server)
func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "unknown"
	}
	for _, addr := range addrs {
		if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
			if ipNet.IP.To4() != nil {
				return ipNet.IP.String()
			}
		}
	}
	return "unknown"
}

func main() {
	// Load .env - must run before anything else to ensure environment variables are set
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading config from environment")
	}

	// Connect to PostgreSQL
	db.Connect()

	// if err := storage.Connect(); err != nil {
	// 	log.Fatalf("Failed to connect to CEPH storage: %v", err)
	// }
	// log.Println("CEPH storage client initialized")

	// if err := storage.TestConnection(context.Background()); err != nil {
	// 	log.Printf("WARNING: CEPH connectivity test failed: %v", err)
	// 	log.Printf("Server will continue running but image uploads will fail until CEPH is reachable")
	// } else {
	// 	log.Println("CEPH storage connected and verified successfully")
	// }

	// gin.Default() includes Logger and Recovery middleware
	router := gin.Default()

	imageStore := storage.NewLocalStore()

	privateKeyPEM, err := os.ReadFile(os.Getenv("RSA_PRIVATE_KEY_PATH"))
	if err != nil {
		log.Fatalf("Failed to read private key: %v", err)
	}
	certPEM, err := os.ReadFile(os.Getenv("RSA_CERTIFICATE_PATH"))
	if err != nil {
		log.Fatalf("Failed to read certificate: %v", err)
	}
	keyPair, err := crypto.LoadKeyPairFromPEM(privateKeyPEM, certPEM)
	if err != nil {
		log.Fatalf("Failed to load key pair: %v", err)
	}
	decrypter := crypto.NewDecrypter(keyPair)

	// ── Dependency injection ──────────────────────────────────────────────
	// Repositories — talk to DB
	residentRepo := repository.NewResidentRepository(db.DB)
	consentRepo := repository.NewConsentRepository(db.DB)
	captureRepo := repository.NewCaptureRepository(db.DB)
	cameraSpecRepo := repository.NewCameraSpecRepository(db.DB)
	deviceRepo := repository.NewDeviceRepository(db.DB)
	dashboardRepo := repository.NewDashboardRepository(db.DB)
	quotaRepo := repository.NewQuotaRepository(db.DB)
	operatorRepo := repository.NewOperatorRepository(db.DB)
	refreshTokenRepo := repository.NewRefreshTokenRepository(db.DB)

	// Services — business logic
	residentService := service.NewResidentService(residentRepo, captureRepo, consentRepo)
	consentService := service.NewConsentService(consentRepo, residentRepo)
	captureService := service.NewCaptureService(db.DB, captureRepo, residentRepo, imageStore, decrypter)
	deviceService := service.NewDeviceService(deviceRepo, cameraSpecRepo)
	dashboardService := service.NewDashboardService(dashboardRepo)
	quotaService := service.NewQuotaService(quotaRepo)
	operatorService := service.NewOperatorService(operatorRepo)

	// Handlers — HTTP layer
	residentHandler := handler.NewResidentHandler(residentService)
	consentHandler := handler.NewConsentHandler(consentService)
	captureHandler := handler.NewCaptureHandler(captureService)
	deviceHandler := handler.NewDeviceHandler(deviceService)
	dashboardHandler := handler.NewDashboardHandler(dashboardService, quotaService)
	quotaHandler := handler.NewQuotaHandler(quotaService)
	devHandler := handler.NewDevHandler(operatorRepo)
	operatorHandler := handler.NewOperatorHandler(operatorService)
	authHandler := handler.NewAuthHandler(operatorService, operatorRepo, refreshTokenRepo)
	adminHandler := handler.NewAdminHandler(operatorService)
	participantHandler := handler.NewParticipantHandler(residentService)

	// ── Routes ───────────────────────────────────────────────────────────
	api := router.Group("/clf/v1")
	{
		// Health check
		api.GET("/health", func(ctx *gin.Context) {
			ctx.JSON(http.StatusOK, gin.H{
				"status":  "ok",
				"service": "contactless-fingerprint-backend",
			})
		})
		api.POST("/auth/token", authHandler.IssueToken)
		api.POST("/auth/refresh", authHandler.Refresh)
		api.POST("/auth/logout", authHandler.Logout)
		api.POST("/dev/operators/register", devHandler.RegisterTestOperator)
		api.DELETE("/dev/reset", residentHandler.Reset)

		admin := api.Group("/admin")
		admin.Use(middleware.RequireAdminKey())
		{
			admin.POST("/allowed-operators", adminHandler.AddAllowedOperator)
			admin.POST("/operators/fraud", adminHandler.SetOperatorFraud)
		}

		protected := api.Group("")
		protected.Use(middleware.RequireAuth())
		{
			protected.POST("/residents/lookup", residentHandler.LookupOrCreate)
			protected.POST("/residents/consent", consentHandler.Record)
			protected.POST("/operators/lookup", operatorHandler.LookupOrCreate)
			protected.POST("/participants", participantHandler.Create)
			protected.GET("/participants/:participant_id", participantHandler.Get)
			protected.POST("/captures", captureHandler.Upload)
			protected.POST("/captures/batch", captureHandler.BatchUpload)
			protected.POST("/devices/register", deviceHandler.Register)
			protected.GET("/dashboard/overview", dashboardHandler.Overview)
			protected.GET("/dashboard/diversity", dashboardHandler.Diversity)
			protected.GET("/dashboard/fingers", dashboardHandler.Fingers)
			protected.GET("/dashboard/alerts", dashboardHandler.Alerts)
			protected.GET("/quota/check", quotaHandler.Check)
			protected.POST("/quota/override", quotaHandler.LogOverride)
		}
	}

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8000"
	}

	localIP := getLocalIP()
	log.Printf("Server starting on port %s...", port)
	log.Printf("Local access:   http://localhost:%s", port)
	log.Printf("Network access: http://%s:%s   <-- use this IP in Android's local.properties", localIP, port)

	router.Run(":" + port)
}
