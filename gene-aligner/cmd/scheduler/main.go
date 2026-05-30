package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gene-aligner/internal/api"
	"gene-aligner/internal/config"
	"gene-aligner/internal/database"
	"gene-aligner/internal/exporter"
	"gene-aligner/internal/queue"
	"gene-aligner/internal/scheduler"
	"gene-aligner/internal/service"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "gene-aligner/docs"
)

func main() {
	cfg := config.Load()

	db, err := database.ConnectAndMigrate(cfg)
	if err != nil {
		log.Fatalf("failed to connect and migrate database: %v", err)
	}

	q, err := queue.NewClient(cfg)
	if err != nil {
		log.Fatalf("failed to create queue client: %v", err)
	}

	sched := scheduler.New(db, q, cfg)

	heatmapGen := exporter.NewHeatmapGenerator(
		"./scripts/heatmap.py",
		"./data/heatmaps",
	)
	if heatmapGen.IsAvailable() {
		log.Println("heatmap generation enabled (matplotlib/seaborn available)")
	} else {
		log.Println("heatmap generation disabled (matplotlib/seaborn not found)")
	}

	svc := service.New(db, sched, cfg, heatmapGen)

	handler := api.New(svc, cfg)

	router := gin.Default()
	handler.SetupRoutes(router)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.Static("/web/static", "./web/static")
	router.Static("/data/heatmaps", "./data/heatmaps")

	router.LoadHTMLGlob("web/templates/*")
	router.GET("/web", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := sched.Start(ctx); err != nil {
		log.Fatalf("failed to start scheduler: %v", err)
	}

	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: router,
	}

	go func() {
		log.Printf("scheduler server listening on port %s", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down scheduler server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("server forced shutdown: %v", err)
	}

	cancel()

	if err := q.Close(); err != nil {
		log.Printf("error closing queue client: %v", err)
	}

	sqlDB, err := db.DB()
	if err == nil {
		_ = sqlDB.Close()
	}

	log.Println("scheduler server exited")
}
