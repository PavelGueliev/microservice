package cache

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/sirupsen/logrus"
	"task4/domain"
)

const cacheUserKey = "cache:users"

func (s *Service) CacheUsers(ctx context.Context, users []domain.User) {
	if s.cacheUsersTTL == 0 {
		logrus.WithField("cache", "users").Debug("cache is disable")
		return
	}

	usersJSONToStore, err := json.Marshal(&users)
	if err != nil {
		logrus.Error("GetAllUsers: ", err)
	}

	err = s.repo.rds.SetStr(ctx, cacheUserKey, string(usersJSONToStore), s.cacheUsersTTL)
	if err != nil {
		logrus.Error("GetAllUsers: ", err)
	}

	logrus.Debugf("cache stored for %vs", s.cacheLTasksTTL)
}

func (s *Service) GetUsers(ctx context.Context) (users []domain.User, err error) {
	if s.cacheUsersTTL == 0 {
		return users, errors.New("cache is disable")
	}

	usersJSON, err := s.repo.rds.GetStr(ctx, cacheUserKey)
	if err == nil && usersJSON != "" {
		err = json.Unmarshal([]byte(usersJSON), &users)
		if err == nil {
			logrus.Info("[module:cache] GetAllUsers from redis")
			return users, nil
		}
		logrus.Error("[module:cache] GetAllUsers: unmarshal err: ", err)
	} else if err != nil {
		logrus.Error("[module:cache] GetAllUsers: ", err)
	}

	return users, nil
}

func (s *Service) ClearUsers(ctx context.Context) {
	logrus.Debug("[module:cache] clear users cache")
	err := s.repo.rds.Del(ctx, cacheUserKey)
	if err != nil {
		logrus.Error("[module:cache] GetAllUsers: ", err)
	}
}
