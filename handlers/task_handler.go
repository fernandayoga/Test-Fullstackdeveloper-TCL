package handlers

import (
	"strconv"

	"stability-test-task-api/models"
	"stability-test-task-api/store"

	"github.com/gofiber/fiber/v2"
)

func GetTasks(c *fiber.Ctx) error {
	tasks := store.GetAllTasks()
	return c.JSON(tasks)
}

func GetTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	// Fix Bug 2: handle error parsing ID
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid id",
		})
	}

	task := store.GetTaskByID(id)

	// Fix Bug 1: return 404 bukan 200
	if task == nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "task not found",
		})
	}

	return c.JSON(task)
}

func CreateTask(c *fiber.Ctx) error {
	var task models.Task

	if err := c.BodyParser(&task); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	// Fix Bug 3: validasi title tidak boleh kosong
	if task.Title == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "title is required",
		})
	}

	// Auto increment ID
	if len(store.Tasks) > 0 {
		task.ID = store.Tasks[len(store.Tasks)-1].ID + 1
	} else {
		task.ID = 1
	}

	store.AddTask(task)

	// Fix Bug 4: return 201 Created
	return c.Status(201).JSON(task)
}

func DeleteTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	// Fix Bug 5a: handle error parsing ID
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid id",
		})
	}

	// Fix Bug 5b: cek apakah task exist sebelum delete
	task := store.GetTaskByID(id)
	if task == nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "task not found",
		})
	}

	store.DeleteTask(id)

	return c.JSON(fiber.Map{
		"message": "deleted",
	})
}

func UpdateTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid id",
		})
	}

	task := store.GetTaskByID(id)
	if task == nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "task not found",
		})
	}

	var updated models.Task
	if err := c.BodyParser(&updated); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	result := store.UpdateTask(id, updated)

	return c.JSON(result)
}