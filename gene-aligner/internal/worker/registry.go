package worker

import (
	"context"
	"time"

	"gene-aligner/internal/model"
	"gene-aligner/internal/queue"

	"gorm.io/gorm"
)

type RegistryClient struct {
	queue *queue.Client
	db    *gorm.DB
}

func NewRegistryClient(q *queue.Client, db *gorm.DB) *RegistryClient {
	return &RegistryClient{
		queue: q,
		db:    db,
	}
}

func (r *RegistryClient) Register(ctx context.Context, node *model.WorkerNode) error {
	var existing model.WorkerNode
	err := r.db.WithContext(ctx).Where("id = ?", node.ID).First(&existing).Error
	if err == gorm.ErrRecordNotFound {
		return r.db.WithContext(ctx).Create(node).Error
	}
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&existing).Updates(map[string]interface{}{
		"host_name":      node.HostName,
		"ip_address":     node.IPAddress,
		"port":           node.Port,
		"status":         node.Status,
		"last_heartbeat": node.LastHeartbeat,
	}).Error
}

func (r *RegistryClient) Deregister(ctx context.Context, nodeID string) error {
	return r.db.WithContext(ctx).Model(&model.WorkerNode{}).
		Where("id = ?", nodeID).
		Update("status", "offline").Error
}

func (r *RegistryClient) UpdateHeartbeat(ctx context.Context, nodeID string) error {
	return r.db.WithContext(ctx).Model(&model.WorkerNode{}).
		Where("id = ?", nodeID).
		Update("last_heartbeat", time.Now().UTC()).Error
}

func (r *RegistryClient) ListActiveWorkers(ctx context.Context) ([]*model.WorkerNode, error) {
	var workers []*model.WorkerNode
	err := r.db.WithContext(ctx).
		Where("status != ?", "offline").
		Find(&workers).Error
	if err != nil {
		return nil, err
	}
	return workers, nil
}

func (r *RegistryClient) GetWorker(ctx context.Context, nodeID string) (*model.WorkerNode, error) {
	var worker model.WorkerNode
	err := r.db.WithContext(ctx).Where("id = ?", nodeID).First(&worker).Error
	if err != nil {
		return nil, err
	}
	return &worker, nil
}
