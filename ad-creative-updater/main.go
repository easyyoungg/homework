package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"time"

	"ad-creative-updater/internal/api"
	"ad-creative-updater/internal/fileio"
	"ad-creative-updater/internal/processor"
)

const (
	workersCount      = 10
	rateLimitInterval = 100 * time.Millisecond
)

var (
	batchSize    int
	batchPercent int
	rollbackMode bool
	inputFile    string
)

func init() {
	flag.IntVar(&batchSize, "batch-size", 0, "Number of ads to process in this batch")
	flag.IntVar(&batchPercent, "batch-percent", 100, "Percentage of ads to process")
	flag.BoolVar(&rollbackMode, "rollback", false, "Run in rollback mode")
	flag.StringVar(&inputFile, "input", "tasks.csv", "Input CSV file path")
}

func main() {
	flag.Parse()
	rand.Seed(time.Now().UnixNano())

	tasks, err := fileio.ReadTasks(inputFile)
	if err != nil {
		fmt.Printf("读取文件失败: %v\n", err)
		os.Exit(1)
	}

	if batchPercent < 100 {
		count := len(tasks) * batchPercent / 100
		tasks = tasks[:count]
	} else if batchSize > 0 && batchSize < len(tasks) {
		tasks = tasks[:batchSize]
	}

	client := api.NewMockAPIClient(rateLimitInterval)

	processor.ProcessTasks(tasks, client, workersCount, rollbackMode)

	outputFile := "results.csv"
	if rollbackMode {
		outputFile = "rollback_results.csv"
	}
	if err := fileio.WriteResults(tasks, outputFile); err != nil {
		fmt.Printf("写入结果失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("处理完成! 结果已保存到 %s\n", outputFile)

	successCount := 0
	for _, task := range tasks {
		if task.Status == "succeeded" || task.Status == "rolled_back" {
			successCount++
		}
	}
	fmt.Printf("成功: %d, 失败: %d, 成功率: %.2f%%\n",
		successCount, len(tasks)-successCount, float64(successCount)*100/float64(len(tasks)))
}
