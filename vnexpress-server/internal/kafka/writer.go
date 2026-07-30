package kafka

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/segmentio/kafka-go"
)

type Config struct {
	Brokers []string
}

type Writer struct {
	writer *kafka.Writer
}

func (cfg *Config) Validate() error {
	if len(cfg.Brokers) == 0 {
		return errors.New("Cannot create a kafka writer with an empty list of brokers")
	}
	return nil
}

func NewWriter(cfg Config) (*Writer, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	kafkaWriter := &kafka.Writer{
		Addr: kafka.TCP(cfg.Brokers...),
	}
	return &Writer{
		writer: kafkaWriter,
	}, nil
}

func (w *Writer) WriteJSON(ctx context.Context, topic string, key string, payload any) error {
	if w == nil || w.writer == nil {
		return errors.New("kafka.(*Writer).WriteMessages: cannot create a kafka writer")
	}

	value, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	msg := kafka.Message{
		Key:   []byte(key),
		Topic: topic,
		Value: value,
	}
	return w.writer.WriteMessages(ctx, msg)
}

func (w *Writer) Close() error {
	if w == nil || w.writer == nil {
		return nil
	}

	return w.writer.Close()
}
