package store

import "stability-test-task-api/models"

var Tasks = []models.Task{
	{ID: 1, Title: "Learn Go", Done: false},
	{ID: 2, Title: "Build API", Done: false},
}

func GetAllTasks() []models.Task {
	return Tasks
}

func GetTaskByID(id int) *models.Task {
	for i, t := range Tasks {
		if t.ID == id {
			return &Tasks[i]
		}
	}
	return nil
}

func AddTask(task models.Task) {
	Tasks = append(Tasks, task)
}

func DeleteTask(id int) {
	for i, t := range Tasks {
		if t.ID == id {
			Tasks = append(Tasks[:i], Tasks[i+1:]...)
		}
	}
}

func UpdateTask(id int, updated models.Task) *models.Task {
	for i, t := range Tasks {
		if t.ID == id {
			if updated.Title != "" {
				Tasks[i].Title = updated.Title
			}
			Tasks[i].Done = updated.Done
			return &Tasks[i]
		}
	}
	return nil
}
