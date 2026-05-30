package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gene-aligner/internal/config"
	"gene-aligner/internal/database"
	"gene-aligner/internal/queue"
	"gene-aligner/internal/worker"

	"github.com/google/uuid"
)

func main() {
	idFlag := flag.String("id", "", "Worker ID (auto-generated if empty)")
	hostnameFlag := flag.String("hostname", "", "Worker hostname")
	ipFlag := flag.String("ip", "127.0.0.1", "Worker IP address")
	portFlag := flag.Int("port", 8081, "Worker port")
	schedulerFlag := flag.String("scheduler", "http://scheduler:8080", "Scheduler API address")
	flag.Parse()

	cfg := config.Load()

	workerID := *idFlag
	if workerID == "" {
		workerID = uuid.New().String()
	}

	hostname := *hostnameFlag
	if hostname == "" {
		h, err := os.Hostname()
		if err == nil {
			hostname = h
		} else {
			hostname = "unknown"
		}
	}

	if err := database.Connect(cfg); err != nil {
		os.Exit(1)
	}
	db := database.GetDB()

	q, err := queue.NewClient(cfg)
	if err != nil {
		os.Exit(1)
	}

	w := worker.New(
		workerID,
		hostname,
		*ipFlag,
		*portFlag,
		*schedulerFlag,
		q,
		db,
		cfg,
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		cancel()
		stopCtx, stopCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer stopCancel()
		w.Stop()
		q.Close()
	}()

	if err := w.Start(ctx); err != nil {
		q.Close()
	}
}
