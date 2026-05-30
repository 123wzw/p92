package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AlignmentTask struct {
	ID               string         `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Status           string         `gorm:"type:varchar(20);not null;default:'pending';index" json:"status"`
	SequenceCount    int            `gorm:"not null;default:0" json:"sequence_count"`
	SequencesJSON    string         `gorm:"type:text;column:sequences_json" json:"sequences_json,omitempty"`
	SimilarityMatrix string         `gorm:"type:text" json:"similarity_matrix,omitempty"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	CompletedAt      *time.Time     `json:"completed_at"`
	Sequences        []Sequence     `gorm:"foreignKey:TaskID" json:"sequences,omitempty"`
	Results          []AlignmentResult `gorm:"foreignKey:TaskID" json:"results,omitempty"`
}

func (AlignmentTask) TableName() string {
	return "alignment_tasks"
}

func (t *AlignmentTask) BeforeCreate(tx *gorm.DB) error {
	if t.ID == "" {
		t.ID = uuid.New().String()
	}
	return nil
}

type Sequence struct {
	gorm.Model
	TaskID  string `gorm:"type:uuid;not null;index" json:"task_id"`
	Name    string `gorm:"type:varchar(255);not null" json:"name"`
	Content string `gorm:"type:text;not null" json:"content"`
	Length  int    `gorm:"not null" json:"length"`
}

func (Sequence) TableName() string {
	return "sequences"
}

type AlignmentResult struct {
	gorm.Model
	TaskID      string  `gorm:"type:uuid;not null;index" json:"task_id"`
	PairIndex   int     `gorm:"not null" json:"pair_index"`
	SeqAName    string  `gorm:"type:varchar(255);not null" json:"seq_a_name"`
	SeqBName    string  `gorm:"type:varchar(255);not null" json:"seq_b_name"`
	Score       float64 `gorm:"not null" json:"score"`
	Identity    float64 `gorm:"not null" json:"identity"`
	Similarity  float64 `gorm:"not null" json:"similarity"`
	GapOpenings int     `gorm:"not null" json:"gap_openings"`
	AlignmentA  string  `gorm:"type:text;not null" json:"alignment_a"`
	AlignmentB  string  `gorm:"type:text;not null" json:"alignment_b"`
}

func (AlignmentResult) TableName() string {
	return "alignment_results"
}

type WorkerNode struct {
	ID             string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	HostName       string     `gorm:"type:varchar(255);not null" json:"host_name"`
	IPAddress      string     `gorm:"type:varchar(45);not null" json:"ip_address"`
	Port           int        `gorm:"not null" json:"port"`
	Status         string     `gorm:"type:varchar(20);not null;default:'idle';index" json:"status"`
	LastHeartbeat  time.Time  `gorm:"not null" json:"last_heartbeat"`
	RegisteredAt   time.Time  `gorm:"not null" json:"registered_at"`
	TaskCount      int        `gorm:"not null;default:0" json:"task_count"`
}

func (WorkerNode) TableName() string {
	return "worker_nodes"
}

func (w *WorkerNode) BeforeCreate(tx *gorm.DB) error {
	if w.ID == "" {
		w.ID = uuid.New().String()
	}
	return nil
}
