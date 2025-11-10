package cache

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/sirupsen/logrus"
	"task4/domain"
)

const cacheTaskKey = "cache:tasks"

func (s *Service) CacheTasks(ctx context.Context, tasks []domain.Task) {
	if s.cacheLTasksTTL == 0 {
		logrus.WithField("cache", "tasks").Debug("cache is disable")
		return
	}

	tasksJSONToStore, err := json.Marshal(&tasks)
	if err != nil {
		logrus.Error("GetAllTasks: ", err)
	}

	err = s.repo.rds.SetStr(ctx, cacheTaskKey, string(tasksJSONToStore), s.cacheLTasksTTL)
	if err != nil {
		logrus.Error("GetAllTasks: ", err)
	}

	logrus.Debugf("cache stored for %vs", s.cacheLTasksTTL)
}

func (s *Service) GetTasks(ctx context.Context) (tasks []domain.Task, err error) {
	if s.cacheLTasksTTL == 0 {
		return tasks, errors.New("cache is disable")
	}

	tasksJSON, err := s.repo.rds.GetStr(ctx, cacheTaskKey)
	if err == nil && tasksJSON != "" {
		err = json.Unmarshal([]byte(tasksJSON), &tasks)
		if err == nil {
			logrus.Info("[module:cache] GetAllTasks from redis")
			return tasks, nil
		}
		logrus.Error("[module:cache] GetAllTasks: unmarshal err: ", err)
	} else if err != nil {
		logrus.Error("[module:cache] GetAllTasks: ", err)
	}

	return tasks, nil
}

func (s *Service) ClearTasks(ctx context.Context) {
	logrus.Debug("[module:cache] clear tasks cache")
	err := s.repo.rds.Del(ctx, cacheTaskKey)
	if err != nil {
		logrus.Error("[module:cache] GetAllTasks: ", err)
	}
}
