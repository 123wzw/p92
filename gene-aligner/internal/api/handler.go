package api

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"gene-aligner/internal/config"
	"gene-aligner/internal/model"
	"gene-aligner/internal/service"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *service.Service
	cfg     *config.Config
}

func New(svc *service.Service, cfg *config.Config) *Handler {
	return &Handler{
		service: svc,
		cfg:     cfg,
	}
}

func (h *Handler) SetupRoutes(router *gin.Engine) {
	router.Use(corsMiddleware())

	router.GET("/health", h.healthCheck)

	v1 := router.Group("/api/v1")
	{
		tasks := v1.Group("/tasks")
		{
			tasks.POST("/upload", h.uploadFasta)
			tasks.POST("/:id/align", h.startAlignment)
			tasks.GET("/:id", h.getTask)
			tasks.GET("", h.listTasks)
			tasks.GET("/:id/matrix", h.getSimilarityMatrix)
			tasks.GET("/:id/heatmap", h.getHeatmap)
			tasks.POST("/:id/heatmap/generate", h.generateHeatmap)
			tasks.GET("/:id/download/results", h.downloadResults)
			tasks.GET("/:id/download/results/excel", h.downloadResultsExcel)
			tasks.GET("/:id/download/matrix", h.downloadMatrix)
			tasks.GET("/:id/download/matrix/excel", h.downloadMatrixExcel)
		}

		workers := v1.Group("/workers")
		{
			workers.POST("/register", h.registerWorker)
			workers.POST("/:id/heartbeat", h.workerHeartbeat)
			workers.DELETE("/:id", h.deregisterWorker)
			workers.GET("", h.listWorkers)
		}
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func errorResponse(c *gin.Context, code int, msg string) {
	c.JSON(code, gin.H{"error": msg})
}

// @Summary Upload FASTA file
// @Description Upload a FASTA format DNA sequence file for alignment
// @Tags tasks
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "FASTA file"
// @Success 200 {object} model.AlignmentTask
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/tasks/upload [post]
func (h *Handler) uploadFasta(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "file field is required")
		return
	}

	content, err := file.Open()
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "failed to read file")
		return
	}
	defer content.Close()

	size := file.Size
	buf := make([]byte, size)
	_, err = content.Read(buf)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "failed to read file content")
		return
	}

	task, err := h.service.UploadFasta(c.Request.Context(), file.Filename, buf)
	if err != nil {
		errorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	c.JSON(http.StatusOK, task)
}

// @Summary Start alignment
// @Description Start sequence alignment for a given task
// @Tags tasks
// @Produce json
// @Param id path string true "Task ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/tasks/{id}/align [post]
func (h *Handler) startAlignment(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		errorResponse(c, http.StatusBadRequest, "task id is required")
		return
	}

	if err := h.service.StartAlignment(c.Request.Context(), taskID); err != nil {
		errorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "alignment started", "task_id": taskID})
}

// @Summary Get task status
// @Description Get task details including sequences and alignment results
// @Tags tasks
// @Produce json
// @Param id path string true "Task ID"
// @Success 200 {object} model.AlignmentTask
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/v1/tasks/{id} [get]
func (h *Handler) getTask(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		errorResponse(c, http.StatusBadRequest, "task id is required")
		return
	}

	task, err := h.service.GetTask(c.Request.Context(), taskID)
	if err != nil {
		errorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	c.JSON(http.StatusOK, task)
}

// @Summary List tasks
// @Description Get a paginated list of alignment tasks
// @Tags tasks
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/tasks [get]
func (h *Handler) listTasks(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	tasks, total, err := h.service.ListTasks(c.Request.Context(), page, pageSize)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"tasks": tasks,
		"total": total,
		"page":  page,
		"page_size": pageSize,
	})
}

// @Summary Get similarity matrix
// @Description Get the similarity matrix for a completed alignment task
// @Tags tasks
// @Produce json
// @Param id path string true "Task ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/tasks/{id}/matrix [get]
func (h *Handler) getSimilarityMatrix(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		errorResponse(c, http.StatusBadRequest, "task id is required")
		return
	}

	matrix, err := h.service.GetSimilarityMatrix(c.Request.Context(), taskID)
	if err != nil {
		errorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task_id": taskID,
		"matrix":  matrix,
	})
}

// @Summary Download results CSV
// @Description Download alignment results as a CSV file
// @Tags tasks
// @Produce text/csv
// @Param id path string true "Task ID"
// @Success 200 {file} file
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/tasks/{id}/download/results [get]
func (h *Handler) downloadResults(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		errorResponse(c, http.StatusBadRequest, "task id is required")
		return
	}

	data, err := h.service.ExportResultsCSV(c.Request.Context(), taskID)
	if err != nil {
		errorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	filename := fmt.Sprintf("alignment_results_%s_%s.csv", taskID, time.Now().Format("20060102150405"))
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Data(http.StatusOK, "text/csv", data)
}

// @Summary Download similarity matrix CSV
// @Description Download the similarity matrix as a CSV file
// @Tags tasks
// @Produce text/csv
// @Param id path string true "Task ID"
// @Success 200 {file} file
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/tasks/{id}/download/matrix [get]
func (h *Handler) downloadMatrix(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		errorResponse(c, http.StatusBadRequest, "task id is required")
		return
	}

	data, err := h.service.ExportMatrixCSV(c.Request.Context(), taskID)
	if err != nil {
		errorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	filename := fmt.Sprintf("similarity_matrix_%s_%s.csv", taskID, time.Now().Format("20060102150405"))
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Data(http.StatusOK, "text/csv", data)
}

// @Summary Register worker node
// @Description Register a new worker node for processing alignment tasks
// @Tags workers
// @Accept json
// @Produce json
// @Param worker body model.WorkerNode true "Worker node info"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/workers/register [post]
func (h *Handler) registerWorker(c *gin.Context) {
	var node model.WorkerNode
	if err := c.ShouldBindJSON(&node); err != nil {
		errorResponse(c, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	node.LastHeartbeat = time.Now()
	node.RegisteredAt = time.Now()
	if node.Status == "" {
		node.Status = "idle"
	}

	if err := h.service.RegisterWorkerNode(c.Request.Context(), &node); err != nil {
		errorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "worker registered", "worker_id": node.ID})
}

// @Summary Deregister worker node
// @Description Remove a worker node from the active pool
// @Tags workers
// @Produce json
// @Param id path string true "Worker ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/workers/{id} [delete]
func (h *Handler) deregisterWorker(c *gin.Context) {
	nodeID := c.Param("id")
	if nodeID == "" {
		errorResponse(c, http.StatusBadRequest, "worker id is required")
		return
	}

	if err := h.service.DeregisterWorkerNode(c.Request.Context(), nodeID); err != nil {
		errorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "worker deregistered", "worker_id": nodeID})
}

// @Summary List active workers
// @Description Get a list of all active worker nodes
// @Tags workers
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} map[string]string
// @Router /api/v1/workers [get]
func (h *Handler) listWorkers(c *gin.Context) {
	workers, err := h.service.ListWorkers(c.Request.Context())
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"workers": workers,
		"count":   len(workers),
	})
}

// @Summary Worker heartbeat
// @Description Update worker heartbeat to keep node alive
// @Tags workers
// @Produce json
// @Param id path string true "Worker ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/workers/{id}/heartbeat [post]
func (h *Handler) workerHeartbeat(c *gin.Context) {
	nodeID := c.Param("id")
	if nodeID == "" {
		errorResponse(c, http.StatusBadRequest, "worker id is required")
		return
	}

	if err := h.service.WorkerHeartbeat(c.Request.Context(), nodeID); err != nil {
		errorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "heartbeat received", "worker_id": nodeID})
}

// @Summary Health check
// @Description Get system health status including database, redis, and worker count
// @Tags system
// @Produce json
// @Success 200 {object} service.HealthStatus
// @Failure 503 {object} map[string]string
// @Router /health [get]
func (h *Handler) healthCheck(c *gin.Context) {
	status := h.service.CheckHealth(c.Request.Context())

	code := http.StatusOK
	if status.Database != "ok" || status.Redis != "ok" {
		code = http.StatusServiceUnavailable
	}

	c.JSON(code, status)
}

// @Summary Get heatmap image
// @Description Get the generated similarity heatmap PNG image
// @Tags tasks
// @Produce image/png
// @Param id path string true "Task ID"
// @Success 200 {file} file
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/tasks/{id}/heatmap [get]
func (h *Handler) getHeatmap(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		errorResponse(c, http.StatusBadRequest, "task id is required")
		return
	}

	path, err := h.service.GetHeatmapPath(taskID)
	if err != nil {
		errorResponse(c, http.StatusNotFound, "heatmap not generated yet, use POST /tasks/"+taskID+"/heatmap/generate first")
		return
	}

	c.File(path)
}

// @Summary Generate heatmap
// @Description Trigger heatmap generation for a completed alignment task
// @Tags tasks
// @Produce json
// @Param id path string true "Task ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/tasks/{id}/heatmap/generate [post]
func (h *Handler) generateHeatmap(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		errorResponse(c, http.StatusBadRequest, "task id is required")
		return
	}

	path, err := h.service.GenerateHeatmap(c.Request.Context(), taskID)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "heatmap generation failed: "+err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "heatmap generated",
		"task_id":     taskID,
		"heatmap_url": "/api/v1/tasks/" + taskID + "/heatmap",
		"file_path":   path,
	})
}

// @Summary Download results as Excel
// @Description Download alignment results as a styled Excel file
// @Tags tasks
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param id path string true "Task ID"
// @Success 200 {file} file
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/tasks/{id}/download/results/excel [get]
func (h *Handler) downloadResultsExcel(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		errorResponse(c, http.StatusBadRequest, "task id is required")
		return
	}

	excelExp, results, sequences, err := h.service.ExportResultsExcel(c.Request.Context(), taskID)
	if err != nil {
		errorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	f, err := excelExp.ExportResults(results, sequences)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "excel generation failed: "+err.Error())
		return
	}

	filename := fmt.Sprintf("alignment_results_%s_%s.xlsx", taskID, time.Now().Format("20060102150405"))
	tmpPath := os.TempDir() + "\\" + filename
	if err := f.SaveAs(tmpPath); err != nil {
		errorResponse(c, http.StatusInternalServerError, "excel save failed: "+err.Error())
		return
	}
	defer os.Remove(tmpPath)

	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.File(tmpPath)
}

// @Summary Download similarity matrix as Excel
// @Description Download the similarity matrix as a color-coded Excel file
// @Tags tasks
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param id path string true "Task ID"
// @Success 200 {file} file
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/tasks/{id}/download/matrix/excel [get]
func (h *Handler) downloadMatrixExcel(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		errorResponse(c, http.StatusBadRequest, "task id is required")
		return
	}

	excelExp, matrix, labels, err := h.service.ExportMatrixExcel(c.Request.Context(), taskID)
	if err != nil {
		errorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	f, err := excelExp.ExportMatrix(matrix, labels)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "excel generation failed: "+err.Error())
		return
	}

	filename := fmt.Sprintf("similarity_matrix_%s_%s.xlsx", taskID, time.Now().Format("20060102150405"))
	tmpPath := os.TempDir() + "\\" + filename
	if err := f.SaveAs(tmpPath); err != nil {
		errorResponse(c, http.StatusInternalServerError, "excel save failed: "+err.Error())
		return
	}
	defer os.Remove(tmpPath)

	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.File(tmpPath)
}
