package taskService

import (
	"context"
	"fmt"
	"github.com/sirupsen/logrus"
	"strconv"
	"task4/domain"
	"task4/internal/cache"
	"task4/internal/kafka"
)

type TaskService interface {
	CreateTask(ctx context.Context, task *domain.Task) error
	GetAllTasks(ctx context.Context) ([]domain.Task, error)
	GetTaskByID(id string) (domain.Task, error)
	UpdateTask(ctx context.Context, id, task string) (domain.Task, error)
	DeleteTask(ctx context.Context, id string) error
	GetTasksForUser(userID uint) ([]domain.Task, error)
}

type taskService struct {
	repo       TaskRepository
	taskSender *kafka.TaskSender
	cache      *cache.Service
}

func NewTaskService(r TaskRepository, ts *kafka.TaskSender, cache *cache.Service) TaskService {
	return &taskService{repo: r, taskSender: ts, cache: cache}
}

func (ts *taskService) CreateTask(ctx context.Context, task *domain.Task) error {
	if err := ts.repo.CreateTask(task); err != nil {
		return err
	}
	if err := ts.taskSender.Send(strconv.Itoa(task.ID), task.CreatedAt); err != nil {
		fmt.Printf("Kafka error %v\n", err)
	}
	ts.cache.ClearTasks(ctx)
	return nil
}

func (ts *taskService) GetAllTasks(ctx context.Context) ([]domain.Task, error) {
	tasks, err := ts.cache.GetTasks(ctx)
	if err == nil && len(tasks) > 0 {
		logrus.Info("[tasks] Successfully retrieved tasks from Redis cache")
		return tasks, err
	}
	if err != nil {
		logrus.Warnf("[tasks] Cache unavailable or empty: %v", err)
	}

	tasksDB, err := ts.repo.GetAllTasks()
	if err != nil {
		logrus.Errorf("[tasks] Failed to fetch tasks from DB: %v", err)
		return nil, err
	}
	logrus.Info("[tasks] Retrieved from Postgres")

	ts.cache.CacheTasks(ctx, tasksDB)
	return tasksDB, nil
}

func (ts *taskService) GetTaskByID(id string) (domain.Task, error) {
	return ts.repo.GetTaskByID(id)
}

func (ts *taskService) UpdateTask(ctx context.Context, id, task string) (domain.Task, error) {
	existing, err := ts.repo.GetTaskByID(id)
	if err != nil {
		return domain.Task{}, err
	}

	existing.Task = task

	if err := ts.repo.UpdateTask(existing); err != nil {
		return domain.Task{}, err
	}
	ts.cache.ClearTasks(ctx)
	return existing, nil
}

func (ts *taskService) DeleteTask(ctx context.Context, id string) error {
	ts.cache.ClearTasks(ctx)
	return ts.repo.DeleteTask(id)
}
func (ts *taskService) GetTasksForUser(userID uint) ([]domain.Task, error) {
	return ts.repo.GetTasksForUser(userID)
}
