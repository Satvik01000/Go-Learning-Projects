package functions

import (
	"encoding/json"
	"log/slog"
	"os"
)

type Status string

const (
	StatusToDo       Status = "todo"
	StatusInProgress Status = "in-progress"
	StatusDone       Status = "done"
)

type Task struct {
	Id          int    `json:"id"`
	Description string `json:"description"`
	Status      Status `json:"status"`
}

func Add(t Task) {
	filePath := "functions/tasks.json"

	file, err := os.ReadFile(filePath)
	if err != nil {
		slog.Error("Error reading tasks file", "error", err)
		return
	}

	var tasks []Task
	err = json.Unmarshal(file, &tasks)
	if err != nil {
		slog.Error("Error unmarshalling tasks file", "error", err)
		return
	}

	tasks = append(tasks, t)

	jsonData, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		slog.Error("Error marshalling tasks file", "error", err)
		return
	}

	err = os.WriteFile(filePath, jsonData, 0644)
	if err != nil {
		slog.Error("Error writing tasks file", "error", err)
		return
	}
}
