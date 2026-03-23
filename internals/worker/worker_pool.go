package worker

import "sync"

type Task interface {
	Process()
}

type WorkerPool struct {
	Tasks       []Task
	Concurrency uint32
	tasksChan   chan Task
	wg          sync.WaitGroup
}

func (wp *WorkerPool) worker() {
	defer wp.wg.Done()

	for task := range wp.tasksChan {
		task.Process()
	}
}

func (wp *WorkerPool) Run() {
	wp.tasksChan = make(chan Task, len(wp.Tasks))

	for i := 0; i < int(wp.Concurrency); i++ {
		wp.wg.Add(1)
		go wp.worker()
	}

	for _, task := range wp.Tasks {
		wp.tasksChan <- task
	}

	close(wp.tasksChan)
	wp.wg.Wait()
}
