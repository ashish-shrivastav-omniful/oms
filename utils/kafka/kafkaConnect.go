package utils

import (
	"context"
	"fmt"

	"oms/kafkaServices"

	"time"

	"github.com/omniful/go_commons/kafka"
	"github.com/omniful/go_commons/pubsub"
	"github.com/omniful/go_commons/pubsub/interceptor"
)

type KafkaHandler struct {
	
}

var (
	KProducer *kafka.ProducerClient
	KConsumer *kafka.ConsumerClient
)

func NewKafkaHandler() *KafkaHandler{
	return &KafkaHandler{
		
	}
}

func (h *KafkaHandler) Process (ctx context.Context, msg *pubsub.Message) error {
	fmt.Println("processing kafka message ")
	
	kafkaServices.UpdateInventory(ctx, msg.Value); 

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


	handler := h
	consumer.RegisterHandler("order-created", handler)
	KConsumer = consumer

	//start kafka consumer for order-created
	// run Kafka consumer in background so main goroutine can continue
	go consumer.Subscribe(ctx)
}