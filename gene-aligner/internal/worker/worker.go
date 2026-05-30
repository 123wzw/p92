package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"gene-aligner/internal/algorithm"
	"gene-aligner/internal/config"
	"gene-aligner/internal/model"
	"gene-aligner/internal/queue"

	"gorm.io/gorm"
)

type Worker struct {
	id            string
	hostname      string
	ipAddr        string
	port          int
	schedulerAddr string
	queue         *queue.Client
	db            *gorm.DB
	cfg           *config.Config
	status        string
	done          chan struct{}
	httpClient    *http.Client
}

func New(id, hostname, ipAddr string, port int, schedulerAddr string, q *queue.Client, db *gorm.DB, cfg *config.Config) *Worker {
	return &Worker{
		id:            id,
		hostname:      hostname,
		ipAddr:        ipAddr,
		port:          port,
		schedulerAddr: schedulerAddr,
		queue:         q,
		db:            db,
		cfg:           cfg,
		status:        "idle",
		done:          make(chan struct{}),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (w *Worker) Start(ctx context.Context) error {
	if err := w.registerWithScheduler(); err != nil {
		return fmt.Errorf("failed to register with scheduler: %w", err)
	}

	heartbeatInterval := time.Duration(w.cfg.HeartbeatInterval) * time.Second
	heartbeatTicker := time.NewTicker(heartbeatInterval)
	defer heartbeatTicker.Stop()

	go func() {
		for {
			select {
			case <-w.done:
				return
			case <-ctx.Done():
				return
			case <-heartbeatTicker.C:
				if err := w.sendHeartbeat(ctx); err != nil {
				}
			}
		}
	}()

	for {
		select {
		case <-w.done:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		task, err := w.queue.PopTask(ctx)
		if err != nil {
			select {
			case <-w.done:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(1 * time.Second):
				continue
			}
		}
		if task == nil {
			time.Sleep(100 * time.Millisecond)
			continue
		}

		w.status = "busy"
		_ = w.sendHeartbeat(ctx)

		result := algorithm.Align(task.SeqA, task.SeqB, algorithm.DefaultScoreMatrix())

		resultMsg := queue.ResultMessage{
			TaskID:      task.TaskID,
			PairIndex:   task.PairIndex,
			Score:       result.Score,
			Identity:    result.Identity,
			Similarity:  result.Similarity,
			GapOpenings: result.GapOpenings,
			AlignmentA:  result.AlignmentA,
			AlignmentB:  result.AlignmentB,
			SeqAName:    task.SeqAName,
			SeqBName:    task.SeqBName,
		}

		if err := w.queue.PushResult(ctx, resultMsg); err != nil {
		}

		w.status = "idle"
		_ = w.sendHeartbeat(ctx)
	}
}

func (w *Worker) registerWithScheduler() error {
	node := w.Info()
	data, err := json.Marshal(node)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("%s/api/v1/workers/register", w.schedulerAddr)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	var backoff = []time.Duration{1 * time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second}
	var lastErr error

	for _, delay := range backoff {
		resp, err := w.httpClient.Do(req)
		if err == nil {
			defer resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				return nil
			}
			lastErr = fmt.Errorf("scheduler returned status %d", resp.StatusCode)
		} else {
			lastErr = err
		}
		time.Sleep(delay)
	}

	return fmt.Errorf("failed to register after retries: %w", lastErr)
}

func (w *Worker) Stop() {
	select {
	case <-w.done:
		return
	default:
		close(w.done)
	}

	url := fmt.Sprintf("%s/api/v1/workers/%s", w.schedulerAddr, w.id)
	req, _ := http.NewRequest("DELETE", url, nil)
	_, _ = w.httpClient.Do(req)
}

func (w *Worker) sendHeartbeat(ctx context.Context) error {
	url := fmt.Sprintf("%s/api/v1/workers/%s/heartbeat", w.schedulerAddr, w.id)
	req, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return err
	}

	resp, err := w.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	return fmt.Errorf("heartbeat failed with status %d", resp.StatusCode)
}

func (w *Worker) Info() *model.WorkerNode {
	return &model.WorkerNode{
		ID:            w.id,
		HostName:      w.hostname,
		IPAddress:     w.ipAddr,
		Port:          w.port,
		Status:        w.status,
		LastHeartbeat: time.Now().UTC(),
		RegisteredAt:  time.Now().UTC(),
	}
}
