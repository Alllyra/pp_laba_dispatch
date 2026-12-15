package infra

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

type Event struct {
	Owner, ID, Title, Status string
	Team                     []int32
	XP, Shift                int
}

var topics = []string{"mission.completed", "mission.failed", "mission.cancelled"}

func (e Event) Topic() string {
	switch e.Status {
	case "completed":
		return topics[0]
	case "failed":
		return topics[1]
	default:
		return topics[2]
	}
}

const broker = "kafka:29092"

type Producer struct {
	writer *kafka.Writer
}

func NewProducer() Producer {
	return Producer{writer: &kafka.Writer{
		Addr:         kafka.TCP(broker),
		RequiredAcks: kafka.RequireAll,
		BatchTimeout: 10 * time.Millisecond,
	}}
}

func message(e Event) kafka.Message {
	data, _ := json.Marshal(e)
	return kafka.Message{Topic: e.Topic(), Key: []byte(e.ID), Value: data}
}

func (p Producer) Publish(e Event) error {
	return p.writer.WriteMessages(bg, message(e))
}

// Коммит после успешной записи в БД. Повторную доставку учитывают обработчики.
func Consume(group string, handle func(Event) error) {
	r := kafka.NewReader(kafka.ReaderConfig{Brokers: []string{broker}, GroupID: group, GroupTopics: topics, MaxWait: time.Second})
	for {
		if err := receive(r, handle); err != nil {
			log.Print(err)
			time.Sleep(time.Second)
		}
	}
}

type reader interface {
	FetchMessage(context.Context) (kafka.Message, error)
	CommitMessages(context.Context, ...kafka.Message) error
}

func receive(r reader, handle func(Event) error) error {
	m, err := r.FetchMessage(bg)
	if err != nil {
		return err
	}
	var e Event
	if json.Unmarshal(m.Value, &e) == nil && e.ID != "" {
		for {
			err = handle(e)
			if err == nil {
				break
			}
			log.Print(err)
			time.Sleep(time.Second)
		}
	}
	return r.CommitMessages(bg, m)
}
