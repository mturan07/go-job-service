package worker

import (
	"context"
	"log"

	"github.com/mturan07/go-job-service/internal/queue"
)

type WorkerPool struct {
	workerCount int
	queue       *queue.Queue
}

func New(workerCount int, q *queue.Queue) *WorkerPool {
	return &WorkerPool{
		workerCount: workerCount,
		queue:       q,
	}
}

func (wp *WorkerPool) Start(ctx context.Context) {
	for i := 0; i < wp.workerCount; i++ {
		go wp.worker(ctx, i)
	}
}

func (wp *WorkerPool) worker(ctx context.Context, id int) {
	log.Printf("worker %d started", id)

	for {
		select {
		case <-ctx.Done():
			log.Printf("worker %d stopping", id)
			return
		case job := <-wp.queue.Dequeue():
			log.Printf("worker %d processing job %s", id, job.ID)
		}
	}
}
