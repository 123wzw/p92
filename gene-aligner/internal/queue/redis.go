package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gene-aligner/internal/config"

	"github.com/redis/go-redis/v9"
)

type TaskMessage struct {
	TaskID    string `json:"task_id"`
	PairIndex int    `json:"pair_index"`
	SeqA      string `json:"seq_a"`
	SeqB      string `json:"seq_b"`
	SeqAName  string `json:"seq_a_name"`
	SeqBName  string `json:"seq_b_name"`
}

type ResultMessage struct {
	TaskID      string  `json:"task_id"`
	PairIndex   int     `json:"pair_index"`
	Score       int     `json:"score"`
	Identity    float64 `json:"identity"`
	Similarity  float64 `json:"similarity"`
	GapOpenings int     `json:"gap_openings"`
	AlignmentA  string  `json:"alignment_a"`
	AlignmentB  string  `json:"alignment_b"`
	SeqAName    string  `json:"seq_a_name"`
	SeqBName    string  `json:"seq_b_name"`
}

type Client struct {
	rdb            *redis.Client
	workerQueueKey string
	resultQueueKey string
}

func NewClient(cfg *config.Config) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		rdb.Close()
		return nil, fmt.Errorf("redis ping failed: %w", err)
	}
	return &Client{
		rdb:            rdb,
		workerQueueKey: cfg.WorkerQueuePrefix,
		resultQueueKey: cfg.ResultQueuePrefix,
	}, nil
}

func (c *Client) PushTask(ctx context.Context, msg TaskMessage) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal task message: %w", err)
	}
	return c.rdb.LPush(ctx, c.workerQueueKey, data).Err()
}

func (c *Client) PopTask(ctx context.Context) (*TaskMessage, error) {
	result, err := c.rdb.BRPop(ctx, 5*time.Second, c.workerQueueKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, fmt.Errorf("brpop task: %w", err)
	}
	if len(result) < 2 {
		return nil, nil
	}
	var msg TaskMessage
	if err := json.Unmarshal([]byte(result[1]), &msg); err != nil {
		return nil, fmt.Errorf("unmarshal task message: %w", err)
	}
	return &msg, nil
}

func (c *Client) PushResult(ctx context.Context, msg ResultMessage) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal result message: %w", err)
	}
	return c.rdb.LPush(ctx, c.resultQueueKey, data).Err()
}

func (c *Client) PopResult(ctx context.Context) (*ResultMessage, error) {
	result, err := c.rdb.BRPop(ctx, 5*time.Second, c.resultQueueKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, fmt.Errorf("brpop result: %w", err)
	}
	if len(result) < 2 {
		return nil, nil
	}
	var msg ResultMessage
	if err := json.Unmarshal([]byte(result[1]), &msg); err != nil {
		return nil, fmt.Errorf("unmarshal result message: %w", err)
	}
	return &msg, nil
}

func (c *Client) Close() error {
	return c.rdb.Close()
}
