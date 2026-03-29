package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"task-cli/internal/models"
	"time"
)

// getFilePath generates the JSON filename based on the username
func getFilePath(username string) string {
	return fmt.Sprintf("tasks_%s.json", username)
}

// LoadTasks reads the user JSON file and returns the task list
func LoadTasks(username string) ([]models.Task, error) {
	filename := getFilePath(username)

	if _, err := os.Stat(filename); errors.Is(err, os.ErrNotExist) {
		return []models.Task{}, nil
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var tasks []models.Task

	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}

	return tasks, nil
}

// saveTasks saves the task list to the user JSON file
func saveTasks(username string, tasks []models.Task) error {
	filename := getFilePath(username)

	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// AddTask creates a new task, adds it to the user's list, and saves the changes
func AddTask(username string, description string) (models.Task, error) {
	tasks, err := LoadTasks(username)
	if err != nil {
		return models.Task{}, err
	}

	newID := 1
	if len(tasks) > 0 {
		newID = tasks[len(tasks)-1].ID + 1
	}

	newTask := models.Task{
		ID:          newID,
		Description: description,
		Status:      "todo",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		IsDeleted:   false,
	}

	tasks = append(tasks, newTask)

	if err := saveTasks(username, tasks); err != nil {
		return models.Task{}, err
	}

	return newTask, nil
}

// UpdateTask modifies the description of an existing task
func UpdateTask(username string, id int, newDescription string) error {
	tasks, err := LoadTasks(username)
	if err != nil {
		return err
	}

	for i, task := range tasks {
		if task.ID == id && task.IsDeleted == false {
			tasks[i].Description = newDescription
			tasks[i].UpdatedAt = time.Now()

			return saveTasks(username, tasks)
		}
	}
	return fmt.Errorf("Task with ID %d not found", id)
}

// UpdateStatus changes the status of a task (todo, in-progress, done)
func UpdateStatus(username string, id int, newStatus string) error {
	tasks, err := LoadTasks(username)

	if err != nil {
		return err
	}

	for i, task := range tasks {
		if task.ID == id && task.IsDeleted == false {
			tasks[i].Status = newStatus
			tasks[i].UpdatedAt = time.Now()
			return saveTasks(username, tasks)
		}
	}
	return fmt.Errorf("Task with ID %d not found", id)
}

// DeleteTask deletes a task by its ID
func DeleteTask(username string, id int) error {
	tasks, err := LoadTasks(username)
	if err != nil {
		return err
	}

	for i, task := range tasks {
		if task.ID == id && task.IsDeleted == false {
			tasks[i].IsDeleted = true
			return saveTasks(username, tasks)
			//tasks = append(tasks[:i], tasks[i+1:]...)
			//return saveTasks(username, tasks)
		}
	}
	return fmt.Errorf("Task with ID %d not found", id)
}
