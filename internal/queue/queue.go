package queue

type Job struct {
	ID      string
	Payload string
}

type Queue struct {
	ch chan Job
}

func New(size int) *Queue {
	return &Queue{
		ch: make(chan Job, size),
	}
}

func (q *Queue) Enqueue(job Job) {
	q.ch <- job
}

func (q *Queue) Dequeue() <-chan Job {
	return q.ch
}
