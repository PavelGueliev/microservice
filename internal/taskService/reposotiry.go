package taskService

import (
	"gorm.io/gorm"
	"task4/domain"
)

type TaskRepository interface {
	CreateTask(task *domain.Task) error
	GetAllTasks() ([]domain.Task, error)
	GetTaskByID(id string) (domain.Task, error)
	UpdateTask(task domain.Task) error
	DeleteTask(id string) error
	GetTasksForUser(id uint) ([]domain.Task, error)
}

type taskRepository struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) TaskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) CreateTask(task *domain.Task) error {
	return r.db.Create(&task).Error
}

func (r *taskRepository) GetAllTasks() ([]domain.Task, error) {
	var tasks []domain.Task
	err := r.db.Find(&tasks).Error
	return tasks, err
}

func (r *taskRepository) GetTaskByID(id string) (domain.Task, error) {
	var task domain.Task
	err := r.db.First(&task, "id = ?", id).Error
	return task, err
}

func (r *taskRepository) UpdateTask(task domain.Task) error {
	return r.db.Save(&task).Error
}

func (r *taskRepository) DeleteTask(id string) error {
	return r.db.Delete(&domain.Task{}, "id = ?", id).Error
}
func (r *taskRepository) GetTasksForUser(userID uint) ([]domain.Task, error) {
	var tasks []domain.Task
	err := r.db.Where("user_id = ?", userID).Find(&tasks).Error
	return tasks, err
}
