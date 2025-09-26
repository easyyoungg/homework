package fileio

import (
	"encoding/csv"
	"fmt"
	"os"
	"time"

	"ad-creative-updater/pkg"
)

func ReadTasks(filename string) ([]pkg.Task, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	var tasks []pkg.Task
	for i, record := range records {
		if i == 0 {
			continue
		}
		if len(record) >= 2 {
			tasks = append(tasks, pkg.Task{
				AdID:          record[0],
				NewCreativeID: record[1],
			})
		}
	}
	return tasks, nil
}

func WriteResults(tasks []pkg.Task, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	headers := []string{"ad_id", "old_creative_id", "new_creative_id", "status", "attempts", "backup_time"}
	if err := writer.Write(headers); err != nil {
		return err
	}

	for _, task := range tasks {
		record := []string{
			task.AdID,
			task.OldCreativeID,
			task.NewCreativeID,
			task.Status,
			fmt.Sprintf("%d", task.Attempts),
			task.BackupTime.Format(time.RFC3339),
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	return nil
}
