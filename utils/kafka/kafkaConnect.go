package utils

import (
	"context"
	"fmt"

	"time"

	"oms/kafkaServices"


	"github.com/omniful/go_commons/kafka"
	"github.com/omniful/go_commons/pubsub"
	"github.com/omniful/go_commons/pubsub/interceptor"
)

type KafkaHandler struct {
	Ctx				context.Context
}

var (
	KProducer *kafka.ProducerClient
	KConsumer *kafka.ConsumerClient
)

func NewKafkaHandler(ctx context.Context) *KafkaHandler{
	return &KafkaHandler{
		Ctx: ctx,
	}
}

func (h *KafkaHandler) Process (ctx context.Context, msg *pubsub.Message) error {
	fmt.Println("processing kafka message ")
	
	kafkaServices.UpdateInventory(ctx, msg.Value)

	return nil
}

func (h *KafkaHandler) InitKafka(ctx context.Context){
	cfg := "localhost:9092"

	producer := kafka.NewProducer(
		kafka.WithBrokers([]string{cfg}),
		kafka.WithClientID("oms-producer"),
		kafka.WithKafkaVersion("2.8.1"),
	)
	KProducer = producer


	consumer := kafka.NewConsumer(
		kafka.WithBrokers([]string{cfg}),
		kafka.WithConsumerGroup("inventory-consumer-group"),
		kafka.WithClientID("oms-consumer"),
		kafka.WithRetryInterval(time.Second),
		kafka.WithKafkaVersion("2.8.1"),
	)
	consumer.SetInterceptor(interceptor.NewRelicInterceptor())

	KConsumer = consumer
	handler := h
	consumer.RegisterHandler("my-topic", handler)
	go consumer.Subscribe(context.Background())
	fmt.Println("Kafka Initialized")
}