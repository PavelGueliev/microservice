package kafka

import (
	"encoding/json"
	"fmt"
	"github.com/IBM/sarama"
	"time"
)

type CreatedMessage struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
}

type UserSender struct {
	producer sarama.SyncProducer
	topic    string
}

func NewUserSender(brokers []string) (*UserSender, error) {
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true
	producer, err := sarama.NewSyncProducer(brokers, config)
	if err != nil {
		return nil, err
	}
	return &UserSender{producer: producer, topic: "user-created"}, nil
}

func (u *UserSender) Send(id string, createdAt time.Time) error {
	msg := CreatedMessage{ID: id, CreatedAt: createdAt}
	bytes, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	_, _, err = u.producer.SendMessage(&sarama.ProducerMessage{
		Topic: u.topic,
		Value: sarama.ByteEncoder(bytes),
	})
	return err
}

type TaskSender struct {
	producer sarama.SyncProducer
	topic    string
}

func NewTaskSender(brokers []string) (*TaskSender, error) {
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true
	producer, err := sarama.NewSyncProducer(brokers, config)
	if err != nil {
		return nil, fmt.Errorf("kafka/NewTaskSender : %v", err)
	}
	return &TaskSender{producer: producer, topic: "task-created"}, nil
}

func (t *TaskSender) Send(id string, createdAt time.Time) error {
	msg := CreatedMessage{ID: id, CreatedAt: createdAt}
	bytes, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	_, _, err = t.producer.SendMessage(&sarama.ProducerMessage{
		Topic: t.topic,
		Value: sarama.ByteEncoder(bytes),
	})
	return err
}
