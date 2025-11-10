package redis

import (
	"context"
	"errors"
	"fmt"
	"github.com/redis/go-redis/v9"
	"regexp"
	"strconv"
	"time"
)

type RDS struct {
	rdb *redis.Client
}

type Creds string

//func CredsFromEnv() Creds {
//	return Creds(os.Getenv("REDIS_CREDS"))
//}

func New(creds Creds) (*RDS, error) {
	// parse string: redis://$DB_PASSWORD@$DB_HOST:$DB_PORT/$DB_NAME?sslmode=disable

	pattern := regexp.MustCompile(`redis://(?P<password>[^@]+)@(?P<host>[^:]+):(?P<port>[^/]+)/(?P<dbname>[^?]+)`)
	sub := pattern.FindStringSubmatch(string(creds))

	if len(sub) != 5 {
		return nil, fmt.Errorf("Invalid redis connection string")
	}

	password := sub[1]
	host := sub[2]

	port, err := strconv.Atoi(sub[3])
	if err != nil {
		return nil, err
	}

	dbIndex, err := strconv.Atoi(sub[4])
	if err != nil {
		return nil, err
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%v", host, port),
		Password: password,
		DB:       dbIndex,
	})

	return &RDS{rdb: rdb}, nil
}

//setstr, getstr, del

func (rds *RDS) SetStr(ctx context.Context, key, value string, ttl int) error {
	err := rds.rdb.Set(ctx, key, value, time.Duration(ttl)*time.Second).Err()

	return err
}

func (rds *RDS) GetStr(ctx context.Context, key string) (string, error) {
	v, err := rds.rdb.Get(ctx, key).Result()

	if errors.Is(err, redis.Nil) {
		return "", nil
	} else if err != nil {
		return "", err
	}

	return v, nil
}

func (rds *RDS) Del(ctx context.Context, key string) error {
	err := rds.rdb.Del(ctx, key).Err()

	return err
}
