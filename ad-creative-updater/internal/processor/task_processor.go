package processor

import (
	"context"
	"sync"
	"time"

	"ad-creative-updater/internal/api"
	"ad-creative-updater/pkg"
)

const (
	maxRetries = 3
)

func processTask(client *api.MockAPIClient, task *pkg.Task) {
	// 先备份当前状态
	oldCreative, err := client.BackupCreative(task.AdID)
	if err != nil {
		task.Status = "backup_failed"
		return
	}
	task.OldCreativeID = oldCreative
	task.BackupTime = time.Now()

	baseDelay := 100 * time.Millisecond
	for attempt := 1; attempt <= maxRetries; attempt++ {
		task.Attempts = attempt
		err := client.UpdateCreative(task.AdID, task.NewCreativeID)

		if err == nil {
			task.Status = "succeeded"
			return
		}

		delay := time.Duration(1<<uint(attempt-1)) * baseDelay
		time.Sleep(delay)
	}

	task.Status = "failed"
}

func rollbackTask(client *api.MockAPIClient, task *pkg.Task) {
	if task.OldCreativeID == "" {
		task.Status = "no_backup"
		return
	}

	baseDelay := 100 * time.Millisecond
	for attempt := 1; attempt <= maxRetries; attempt++ {
		err := client.RollbackCreative(task.AdID, task.OldCreativeID)
		if err == nil {
			task.Status = "rolled_back"
			return
		}
		delay := time.Duration(1<<uint(attempt-1)) * baseDelay
		time.Sleep(delay)
	}
	task.Status = "rollback_failed"
}

func worker(ctx context.Context, wg *sync.WaitGroup, taskChan <-chan *pkg.Task, client *api.MockAPIClient, isRollback bool) {
	defer wg.Done()
	for {
		select {
		case task, ok := <-taskChan:
			if !ok {
				return
			}
			if isRollback {
				rollbackTask(client, task)
			} else {
				processTask(client, task)
			}
		case <-ctx.Done():
			return
		}
	}
}

func ProcessTasks(tasks []pkg.Task, client *api.MockAPIClient, workersCount int, isRollback bool) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	taskChan := make(chan *pkg.Task, len(tasks))

	workerCount := workersCount
	if len(tasks) < workerCount {
		workerCount = len(tasks)
	}

	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go worker(ctx, &wg, taskChan, client, isRollback)
	}

	for i := range tasks {
		taskChan <- &tasks[i]
	}
	close(taskChan)

	wg.Wait()
}
