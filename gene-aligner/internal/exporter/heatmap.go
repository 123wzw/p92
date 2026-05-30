package exporter

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"

	"gene-aligner/internal/model"

	"gorm.io/gorm"
)

type HeatmapGenerator struct {
	scriptPath  string
	outputDir   string
	pythonCmd   string
	mu          sync.Mutex
	available   bool
}

func NewHeatmapGenerator(scriptPath, outputDir string) *HeatmapGenerator {
	pythonCmd := "python3"
	if _, err := exec.LookPath("python3"); err != nil {
		if _, err := exec.LookPath("python"); err == nil {
			pythonCmd = "python"
		}
	}

	available := false
	cmd := exec.Command(pythonCmd, "-c", "import matplotlib; import seaborn; import numpy")
	if err := cmd.Run(); err == nil {
		available = true
	}

	os.MkdirAll(outputDir, 0755)

	return &HeatmapGenerator{
		scriptPath: scriptPath,
		outputDir:  outputDir,
		pythonCmd:  pythonCmd,
		available:  available,
	}
}

func (h *HeatmapGenerator) IsAvailable() bool {
	return h.available
}

type HeatmapInput struct {
	Matrix [][]float64 `json:"matrix"`
	Labels []string    `json:"labels"`
}

func (h *HeatmapGenerator) Generate(ctx context.Context, taskID string, matrix [][]float64, labels []string) (string, error) {
	if !h.available {
		return "", fmt.Errorf("python heatmap generation not available: matplotlib/seaborn not installed")
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	input := HeatmapInput{
		Matrix: matrix,
		Labels: labels,
	}

	inputData, err := json.Marshal(input)
	if err != nil {
		return "", fmt.Errorf("marshal heatmap input: %w", err)
	}

	inputPath := filepath.Join(h.outputDir, taskID+"_input.json")
	outputPath := filepath.Join(h.outputDir, taskID+"_heatmap.png")

	if err := os.WriteFile(inputPath, inputData, 0644); err != nil {
		return "", fmt.Errorf("write input file: %w", err)
	}
	defer os.Remove(inputPath)

	cmd := exec.CommandContext(ctx, h.pythonCmd, h.scriptPath,
		"--input", inputPath,
		"--output", outputPath,
		"--title", "Sequence Similarity Heatmap",
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("heatmap generation failed: %w\noutput: %s", err, string(output))
	}

	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		return "", fmt.Errorf("heatmap output file not created")
	}

	return outputPath, nil
}

func (h *HeatmapGenerator) GetHeatmapPath(taskID string) (string, error) {
	path := filepath.Join(h.outputDir, taskID+"_heatmap.png")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return "", fmt.Errorf("heatmap not found for task %s", taskID)
	}
	return path, nil
}

func GetLabelsFromDB(db *gorm.DB, taskID string) ([]string, error) {
	var sequences []model.Sequence
	if err := db.Where("task_id = ?", taskID).Order("id").Find(&sequences).Error; err != nil {
		return nil, err
	}
	labels := make([]string, len(sequences))
	for i, seq := range sequences {
		labels[i] = seq.Name
	}
	return labels, nil
}
