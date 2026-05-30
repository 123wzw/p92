package scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"gene-aligner/internal/config"
	"gene-aligner/internal/model"
	"gene-aligner/internal/queue"

	"gorm.io/gorm"
)

type Scheduler struct {
	db             *gorm.DB
	queue          *queue.Client
	cfg            *config.Config
	workerRegistry map[string]*model.WorkerNode
	mu             sync.RWMutex
}

func New(db *gorm.DB, q *queue.Client, cfg *config.Config) *Scheduler {
	return &Scheduler{
		db:             db,
		queue:          q,
		cfg:            cfg,
		workerRegistry: make(map[string]*model.WorkerNode),
	}
}

type sequenceEntry struct {
	Name     string `json:"name"`
	Sequence string `json:"sequence"`
}

func (s *Scheduler) SubmitTask(ctx context.Context, taskID string) error {
	var task model.AlignmentTask
	if err := s.db.WithContext(ctx).First(&task, "id = ?", taskID).Error; err != nil {
		return fmt.Errorf("load task: %w", err)
	}

	var seqs []sequenceEntry
	if err := json.Unmarshal([]byte(task.SequencesJSON), &seqs); err != nil {
		return fmt.Errorf("parse sequences: %w", err)
	}

	n := len(seqs)
	pairIndex := 0
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			msg := queue.TaskMessage{
				TaskID:    taskID,
				PairIndex: pairIndex,
				SeqA:      seqs[i].Sequence,
				SeqB:      seqs[j].Sequence,
				SeqAName:  seqs[i].Name,
				SeqBName:  seqs[j].Name,
			}
			if err := s.queue.PushTask(ctx, msg); err != nil {
				return fmt.Errorf("push task pair %d: %w", pairIndex, err)
			}
			pairIndex++
		}
	}

	if err := s.db.WithContext(ctx).Model(&task).Updates(map[string]interface{}{
		"status":    "running",
		"updated_at": time.Now(),
	}).Error; err != nil {
		return fmt.Errorf("update task status: %w", err)
	}

	return nil
}

func (s *Scheduler) RegisterWorker(ctx context.Context, node *model.WorkerNode) error {
	s.mu.Lock()
	s.workerRegistry[node.ID] = node
	s.mu.Unlock()

	return s.db.WithContext(ctx).Save(node).Error
}

func (s *Scheduler) DeregisterWorker(ctx context.Context, nodeID string) error {
	s.mu.Lock()
	delete(s.workerRegistry, nodeID)
	s.mu.Unlock()

	return s.db.WithContext(ctx).Model(&model.WorkerNode{}).Where("id = ?", nodeID).Update("status", "offline").Error
}

func (s *Scheduler) GetActiveWorkers() []*model.WorkerNode {
	s.mu.RLock()
	defer s.mu.RUnlock()

	workers := make([]*model.WorkerNode, 0, len(s.workerRegistry))
	for _, w := range s.workerRegistry {
		workers = append(workers, w)
	}
	return workers
}

func (s *Scheduler) SyncWorkersFromDB(ctx context.Context) error {
	var workers []*model.WorkerNode
	if err := s.db.WithContext(ctx).Where("status != ?", "offline").Find(&workers).Error; err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for _, w := range workers {
		s.workerRegistry[w.ID] = w
	}

	return nil
}

func (s *Scheduler) CheckHeartbeats(ctx context.Context) {
	timeout := time.Duration(s.cfg.TaskTimeout) * time.Second
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for id, worker := range s.workerRegistry {
		if time.Since(worker.LastHeartbeat) > timeout {
			worker.Status = "offline"
			_ = s.db.WithContext(ctx).Model(&model.WorkerNode{}).Where("id = ?", id).Updates(map[string]interface{}{
				"status":         "offline",
				"last_heartbeat": worker.LastHeartbeat,
			}).Error
			delete(s.workerRegistry, id)
		}
	}
}

func (s *Scheduler) UpdateWorkerHeartbeat(ctx context.Context, nodeID string) error {
	now := time.Now().UTC()

	s.mu.Lock()
	if worker, exists := s.workerRegistry[nodeID]; exists {
		worker.LastHeartbeat = now
	}
	s.mu.Unlock()

	return s.db.WithContext(ctx).Model(&model.WorkerNode{}).
		Where("id = ?", nodeID).
		Updates(map[string]interface{}{
			"last_heartbeat": now,
		}).Error
}

func (s *Scheduler) Start(ctx context.Context) error {
	_ = s.SyncWorkersFromDB(ctx)

	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.CheckHeartbeats(ctx)
				_ = s.SyncWorkersFromDB(ctx)
			}
		}
	}()

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			result, err := s.queue.PopResult(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				continue
			}
			if result == nil {
				continue
			}

			dbResult := model.AlignmentResult{
				TaskID:      result.TaskID,
				PairIndex:   result.PairIndex,
				SeqAName:    result.SeqAName,
				SeqBName:    result.SeqBName,
				Score:       float64(result.Score),
				Identity:    result.Identity,
				Similarity:  result.Similarity,
				GapOpenings: result.GapOpenings,
				AlignmentA:  result.AlignmentA,
				AlignmentB:  result.AlignmentB,
			}
			if err := s.db.WithContext(ctx).Create(&dbResult).Error; err != nil {
				continue
			}

			s.checkAndCompleteTask(ctx, result.TaskID)
		}
	}()

	go func() {
		stuckTimeout := 10 * time.Minute
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.checkStuckTasks(ctx, stuckTimeout)
			}
		}
	}()

	return nil
}

func (s *Scheduler) checkStuckTasks(ctx context.Context, timeout time.Duration) {
	var tasks []model.AlignmentTask
	if err := s.db.WithContext(ctx).Where("status = ?", "running").Find(&tasks).Error; err != nil {
		return
	}

	cutoff := time.Now().Add(-timeout)
	for _, task := range tasks {
		if task.UpdatedAt.Before(cutoff) {
			_ = s.db.WithContext(ctx).Model(&task).Update("status", "failed")
		}
	}
}

func (s *Scheduler) checkAndCompleteTask(ctx context.Context, taskID string) {
	var task model.AlignmentTask
	if err := s.db.WithContext(ctx).First(&task, "id = ? AND status = ?", taskID, "running").Error; err != nil {
		return
	}

	var seqs []sequenceEntry
	if err := json.Unmarshal([]byte(task.SequencesJSON), &seqs); err != nil {
		return
	}
	n := len(seqs)
	expectedCount := n * (n - 1) / 2

	var count int64
	s.db.WithContext(ctx).Model(&model.AlignmentResult{}).Where("task_id = ?", taskID).Count(&count)

	if int(count) >= expectedCount {
		if err := s.buildSimilarityMatrix(ctx, taskID); err != nil {
			return
		}
		now := time.Now()
		_ = s.db.WithContext(ctx).Model(&task).Updates(map[string]interface{}{
			"status":       "completed",
			"completed_at": now,
			"updated_at":   now,
		}).Error
	}
}

func (s *Scheduler) buildSimilarityMatrix(ctx context.Context, taskID string) error {
	var task model.AlignmentTask
	if err := s.db.WithContext(ctx).First(&task, "id = ?", taskID).Error; err != nil {
		return fmt.Errorf("load task: %w", err)
	}

	var seqs []sequenceEntry
	if err := json.Unmarshal([]byte(task.SequencesJSON), &seqs); err != nil {
		return fmt.Errorf("parse sequences: %w", err)
	}
	n := len(seqs)

	matrix := make([][]float64, n)
	for i := range matrix {
		matrix[i] = make([]float64, n)
		matrix[i][i] = 1.0
	}

	var results []model.AlignmentResult
	if err := s.db.WithContext(ctx).Where("task_id = ?", taskID).Order("pair_index").Find(&results).Error; err != nil {
		return fmt.Errorf("load results: %w", err)
	}

	for _, r := range results {
		i, j := pairIndexToPair(r.PairIndex, n)
		if i >= 0 && j >= 0 {
			matrix[i][j] = r.Similarity / 100.0
			matrix[j][i] = r.Similarity / 100.0
		}
	}

	data, err := json.Marshal(matrix)
	if err != nil {
		return fmt.Errorf("marshal matrix: %w", err)
	}

	return s.db.WithContext(ctx).Model(&task).Update("similarity_matrix", string(data)).Error
}

func pairIndexToPair(index, n int) (int, int) {
	k := index
	for i := 0; i < n; i++ {
		pairsInRow := n - i - 1
		if k < pairsInRow {
			return i, i + 1 + k
		}
		k -= pairsInRow
	}
	return -1, -1
}
