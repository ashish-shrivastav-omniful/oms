package utils

import (
	"context"
	"fmt"

	// "log"
	"oms/config"
	// "oms/services"
	"github.com/omniful/go_commons/sqs"
)

var Queue *sqs.Queue
var SConsumer *sqs.Consumer
var SPublisher *sqs.Publisher

type MyHandler struct{}

func (h *MyHandler) Process (ctx context.Context,message *[]sqs.Message)error{
	fmt.Println("processing in batch...")
	for _,m:=range(*message){
		if err:=h.Handle(m);err!=nil{
			return err
		}
	}
	return nil
}

func (h *MyHandler) Handle (msg sqs.Message)error{
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Recovered from panic! Message: '%s', Panic: %v\n", string(msg.Value), r)
		}
	}()

	fmt.Println("Processing message:", string(msg.Value))
	
	return nil
}


func InitSqsQueue(){
	queueName:="CreateBulkOrderSQS.fifo"
	fmt.Println(config.SqsConfig.Endpoint)
	queue,err:=sqs.NewFifoQueue(context.Background(),queueName,config.SqsConfig)
	if(err!=nil){
		panic(err.Error())
	}
	Queue=queue
	Handler:=&MyHandler{}
	consumer,err:=sqs.NewConsumer(queue,
		uint64(1), uint64(1), Handler, int64(1), int64(30), true, false,
	)
	if(err!=nil ||consumer==nil){
		panic("queue initialization error")
	}
	SConsumer=consumer
	consumer.Start(context.Background())
	publisher:=sqs.NewPublisher(queue)
	SPublisher=publisher
	fmt.Println("queue created successfully!")
}