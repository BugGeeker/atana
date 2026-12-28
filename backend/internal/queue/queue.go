package queue

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
)

// Task 是队列中的一条异步任务。
type Task struct {
	ID      string
	Type    string
	Payload []byte
}

// Handler 处理异步任务。
type Handler func(ctx context.Context, task Task) error

// Queue 是任务队列抽象，支持 Redis(asynq) 与进程内实现。
type Queue interface {
	Enqueue(ctx context.Context, taskType string, payload any) (string, error)
	Start(handler Handler) error
	Name() string
	Close() error
}

type asynqQueue struct {
	client *asynq.Client
	server *asynq.Server
	mux    *asynq.ServeMux
	opt    asynq.RedisClientOpt
}

func NewAsynq(addr, password string, db int) Queue {
	opt := asynq.RedisClientOpt{Addr: addr, Password: password, DB: db}
	return &asynqQueue{
		client: asynq.NewClient(opt),
		opt:    opt,
	}
}

func (a *asynqQueue) Name() string { return "redis-asynq" }

func (a *asynqQueue) Enqueue(ctx context.Context, taskType string, payload any) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	info, err := a.client.EnqueueContext(ctx, asynq.NewTask(taskType, raw), asynq.MaxRetry(1), asynq.Timeout(10*time.Minute))
	if err != nil {
		return "", err
	}
	return info.ID, nil
}

func (a *asynqQueue) Start(handler Handler) error {
	a.server = asynq.NewServer(a.opt, asynq.Config{Concurrency: 4})
	a.mux = asynq.NewServeMux()
	known := []string{"library:scan", "movie:scrape", "series:scrape"}
	for _, taskType := range known {
		name := taskType
		a.mux.HandleFunc(name, func(ctx context.Context, t *asynq.Task) error {
			return handler(ctx, Task{ID: taskIDFromContext(ctx), Type: t.Type(), Payload: t.Payload()})
		})
	}
	return a.server.Start(a.mux)
}

func taskIDFromContext(ctx context.Context) string {
	if info, ok := asynq.GetTaskID(ctx); ok {
		return info
	}
	return ""
}

func (a *asynqQueue) Close() error {
	if a.server != nil {
		a.server.Shutdown()
	}
	return a.client.Close()
}

type memoryQueue struct {
	ch     chan Task
	stop   chan struct{}
	once   sync.Once
	closed bool
	mu     sync.Mutex
}

func NewMemory() Queue {
	return &memoryQueue{
		ch:   make(chan Task, 1024),
		stop: make(chan struct{}),
	}
}

func (m *memoryQueue) Name() string { return "memory" }

func (m *memoryQueue) Enqueue(_ context.Context, taskType string, payload any) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	id := uuid.NewString()
	select {
	case m.ch <- Task{ID: id, Type: taskType, Payload: raw}:
		return id, nil
	default:
		return "", errors.New("任务队列已满")
	}
}

func (m *memoryQueue) Start(handler Handler) error {
	go func() {
		for {
			select {
			case <-m.stop:
				return
			case task := <-m.ch:
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
				_ = handler(ctx, task)
				cancel()
			}
		}
	}()
	return nil
}

func (m *memoryQueue) Close() error {
	m.once.Do(func() {
		m.mu.Lock()
		m.closed = true
		m.mu.Unlock()
		close(m.stop)
	})
	return nil
}
