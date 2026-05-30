package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"

	"gene-aligner/internal/config"
	"gene-aligner/internal/exporter"
	"gene-aligner/internal/fasta"
	"gene-aligner/internal/model"
	"gene-aligner/internal/scheduler"

	"gorm.io/gorm"
)

type Service struct {
	db        *gorm.DB
	scheduler *scheduler.Scheduler
	cfg       *config.Config
	heatmap   *exporter.HeatmapGenerator
	excel     *exporter.ExcelExporter
}

func New(db *gorm.DB, s *scheduler.Scheduler, cfg *config.Config, heatmap *exporter.HeatmapGenerator) *Service {
	return &Service{
		db:        db,
		scheduler: s,
		cfg:       cfg,
		heatmap:   heatmap,
		excel:     exporter.NewExcelExporter(),
	}
}

type sequenceJSON struct {
	Name     string `json:"name"`
	Sequence string `json:"sequence"`
}

func (svc *Service) UploadFasta(ctx context.Context, fileName string, content []byte) (*model.AlignmentTask, error) {
	seqs, err := fasta.Parse(bytes.NewReader(content))
	if err != nil {
		return nil, fmt.Errorf("parse fasta: %w", err)
	}

	for _, seq := range seqs {
		if err := fasta.Validate(seq); err != nil {
			return nil, fmt.Errorf("validate sequence %q: %w", seq.Name, err)
		}
	}

	seqEntries := make([]sequenceJSON, len(seqs))
	for i, seq := range seqs {
		seqEntries[i] = sequenceJSON{
			Name:     seq.Name,
			Sequence: seq.Content,
		}
	}
	seqJSONData, err := json.Marshal(seqEntries)
	if err != nil {
		return nil, fmt.Errorf("marshal sequences: %w", err)
	}

	task := &model.AlignmentTask{
		Status:        "pending",
		SequenceCount: len(seqs),
		SequencesJSON: string(seqJSONData),
	}

	if err := svc.db.WithContext(ctx).Create(task).Error; err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}

	dbSeqs := make([]model.Sequence, len(seqs))
	for i, seq := range seqs {
		dbSeqs[i] = model.Sequence{
			TaskID:  task.ID,
			Name:    seq.Name,
			Content: seq.Content,
			Length:  len(seq.Content),
		}
	}

	if err := svc.db.WithContext(ctx).Create(&dbSeqs).Error; err != nil {
		return nil, fmt.Errorf("save sequences: %w", err)
	}

	task.Sequences = dbSeqs
	return task, nil
}

func (svc *Service) StartAlignment(ctx context.Context, taskID string) error {
	return svc.scheduler.SubmitTask(ctx, taskID)
}

func (svc *Service) GetTask(ctx context.Context, taskID string) (*model.AlignmentTask, error) {
	var task model.AlignmentTask
	if err := svc.db.WithContext(ctx).
		Preload("Sequences").
		Preload("Results").
		First(&task, "id = ?", taskID).Error; err != nil {
		return nil, fmt.Errorf("get task: %w", err)
	}
	return &task, nil
}

func (svc *Service) ListTasks(ctx context.Context, page, pageSize int) ([]*model.AlignmentTask, int64, error) {
	var tasks []*model.AlignmentTask
	var total int64

	offset := (page - 1) * pageSize

	if err := svc.db.WithContext(ctx).Model(&model.AlignmentTask{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count tasks: %w", err)
	}

	if err := svc.db.WithContext(ctx).
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&tasks).Error; err != nil {
		return nil, 0, fmt.Errorf("list tasks: %w", err)
	}

	return tasks, total, nil
}

func (svc *Service) GetSimilarityMatrix(ctx context.Context, taskID string) ([][]float64, error) {
	task, err := svc.GetTask(ctx, taskID)
	if err != nil {
		return nil, err
	}

	if task.SimilarityMatrix != "" {
		var matrix [][]float64
		if err := json.Unmarshal([]byte(task.SimilarityMatrix), &matrix); err == nil {
			return matrix, nil
		}
	}

	n := task.SequenceCount
	matrix := make([][]float64, n)
	for i := range matrix {
		matrix[i] = make([]float64, n)
		matrix[i][i] = 1.0
	}

	nameIndex := make(map[string]int, n)
	for i, seq := range task.Sequences {
		nameIndex[seq.Name] = i
	}

	for _, r := range task.Results {
		i, okI := nameIndex[r.SeqAName]
		j, okJ := nameIndex[r.SeqBName]
		if okI && okJ {
			matrix[i][j] = r.Similarity / 100.0
			matrix[j][i] = r.Similarity / 100.0
		}
	}

	return matrix, nil
}

func (svc *Service) GenerateHeatmap(ctx context.Context, taskID string) (string, error) {
	if svc.heatmap == nil || !svc.heatmap.IsAvailable() {
		return "", fmt.Errorf("heatmap generation is not available")
	}

	matrix, err := svc.GetSimilarityMatrix(ctx, taskID)
	if err != nil {
		return "", err
	}

	labels, err := exporter.GetLabelsFromDB(svc.db, taskID)
	if err != nil {
		return "", err
	}

	path, err := svc.heatmap.Generate(ctx, taskID, matrix, labels)
	if err != nil {
		return "", err
	}

	return path, nil
}

func (svc *Service) GetHeatmapPath(taskID string) (string, error) {
	if svc.heatmap == nil {
		return "", fmt.Errorf("heatmap generator not configured")
	}
	return svc.heatmap.GetHeatmapPath(taskID)
}

func (svc *Service) ExportResultsCSV(ctx context.Context, taskID string) ([]byte, error) {
	task, err := svc.GetTask(ctx, taskID)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	_ = w.Write([]string{"SeqA", "SeqB", "Score", "Identity", "Similarity", "GapOpenings", "AlignmentA", "AlignmentB"})

	for _, r := range task.Results {
		_ = w.Write([]string{
			r.SeqAName,
			r.SeqBName,
			fmt.Sprintf("%.4f", r.Score),
			fmt.Sprintf("%.4f", r.Identity),
			fmt.Sprintf("%.4f", r.Similarity),
			fmt.Sprintf("%d", r.GapOpenings),
			r.AlignmentA,
			r.AlignmentB,
		})
	}

	w.Flush()
	return buf.Bytes(), w.Error()
}

func (svc *Service) ExportResultsExcel(ctx context.Context, taskID string) (*exporter.ExcelExporter, []model.AlignmentResult, []model.Sequence, error) {
	task, err := svc.GetTask(ctx, taskID)
	if err != nil {
		return nil, nil, nil, err
	}
	return svc.excel, task.Results, task.Sequences, nil
}

func (svc *Service) ExportMatrixCSV(ctx context.Context, taskID string) ([]byte, error) {
	task, err := svc.GetTask(ctx, taskID)
	if err != nil {
		return nil, err
	}

	matrix, err := svc.GetSimilarityMatrix(ctx, taskID)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	header := make([]string, 0, len(task.Sequences)+1)
	header = append(header, "")
	for _, seq := range task.Sequences {
		header = append(header, seq.Name)
	}
	_ = w.Write(header)

	for i, row := range matrix {
		record := make([]string, 0, len(row)+1)
		record = append(record, task.Sequences[i].Name)
		for _, val := range row {
			record = append(record, fmt.Sprintf("%.4f", val))
		}
		_ = w.Write(record)
	}

	w.Flush()
	return buf.Bytes(), w.Error()
}

func (svc *Service) ExportMatrixExcel(ctx context.Context, taskID string) (*exporter.ExcelExporter, [][]float64, []string, error) {
	matrix, err := svc.GetSimilarityMatrix(ctx, taskID)
	if err != nil {
		return nil, nil, nil, err
	}

	labels, err := exporter.GetLabelsFromDB(svc.db, taskID)
	if err != nil {
		return nil, nil, nil, err
	}

	return svc.excel, matrix, labels, nil
}

func (svc *Service) RegisterWorkerNode(ctx context.Context, node *model.WorkerNode) error {
	return svc.scheduler.RegisterWorker(ctx, node)
}

func (svc *Service) DeregisterWorkerNode(ctx context.Context, nodeID string) error {
	return svc.scheduler.DeregisterWorker(ctx, nodeID)
}

func (svc *Service) WorkerHeartbeat(ctx context.Context, nodeID string) error {
	return svc.scheduler.UpdateWorkerHeartbeat(ctx, nodeID)
}

func (svc *Service) ListWorkers(_ context.Context) ([]*model.WorkerNode, error) {
	return svc.scheduler.GetActiveWorkers(), nil
}

type HealthStatus struct {
	Database    string `json:"database"`
	Redis       string `json:"redis"`
	Workers     int    `json:"workers"`
	Pending     int64  `json:"pending_tasks"`
	Running     int64  `json:"running_tasks"`
	Completed   int64  `json:"completed_tasks"`
	HeatmapAvai bool   `json:"heatmap_available"`
}

func (svc *Service) CheckHealth(ctx context.Context) *HealthStatus {
	status := &HealthStatus{
		Database:    "ok",
		Redis:       "ok",
		HeatmapAvai: svc.heatmap != nil && svc.heatmap.IsAvailable(),
	}

	sqlDB, err := svc.db.DB()
	if err != nil {
		status.Database = "error"
	} else if err := sqlDB.PingContext(ctx); err != nil {
		status.Database = "error"
	}

	workers := svc.scheduler.GetActiveWorkers()
	status.Workers = len(workers)

	var pending, running, completed int64
	svc.db.WithContext(ctx).Model(&model.AlignmentTask{}).Where("status = ?", "pending").Count(&pending)
	svc.db.WithContext(ctx).Model(&model.AlignmentTask{}).Where("status = ?", "running").Count(&running)
	svc.db.WithContext(ctx).Model(&model.AlignmentTask{}).Where("status = ?", "completed").Count(&completed)

	status.Pending = pending
	status.Running = running
	status.Completed = completed

	return status
}
