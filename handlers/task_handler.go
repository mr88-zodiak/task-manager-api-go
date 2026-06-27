package handlers

import (
	"strconv"
	"strings"

	"stability-test-task-api/models"
	"stability-test-task-api/store"

	"github.com/gofiber/fiber/v2"
)

func GetTasks(c *fiber.Ctx) error {
	tasks := store.GetAllTasks()
	return c.Status(fiber.StatusOK).JSON(tasks)
}

func GetTask(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid ID format, must be an integer",
		})
	}

	task := store.GetTaskByID(id)

	if task == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "task not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(task)
}

func CreateTask(c *fiber.Ctx) error {
	var task models.Task
	if err := c.BodyParser(&task); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "cannot parse JSON body",
		})
	}
	if strings.TrimSpace(task.Title) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "task title is required and cannot be empty",
		})
	}
	task.Done = false

	store.AddTask(&task)
	return c.Status(fiber.StatusCreated).JSON(task)
}
func DeleteTask(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid ID format",
		})
	}
	task := store.GetTaskByID(id)
	if task == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "cannot delete, task not found",
		})
	}

	store.DeleteTask(id)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "task deleted successfully",
	})
}