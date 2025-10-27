package utils

import (
	"context"
	"fmt"

	// "log"
	"oms/config"
	services "oms/services"
	// "oms/services"
	"github.com/omniful/go_commons/sqs"
)

var Queue *sqs.Queue
var SConsumer *sqs.Consumer
var SPublisher *sqs.Publisher

type MyHandler struct{}

func (h *MyHandler) Process (ctx context.Context,message *[]sqs.Message)error{
	fmt.Println("processing in batch...")
	if (ctx==nil){
		ctx=context.Background()
	}
	for _,m:=range(*message){
		if err:=h.Handle(m,ctx);err!=nil{
			return err
		}
	}
	return nil
}

func (h *MyHandler) Handle (msg sqs.Message,ctx context.Context)error{
	if(ctx==nil){
		ctx=context.Background()
	}
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Recovered from panic! Message: '%s', Panic: %v\n", string(msg.Value), r)
		}
	}()
	
	fmt.Println("Processing message:", string(msg.Value))
	services.CreateBulkOrder(string(msg.Value),ctx)
	return nil
}


func InitSqsQueue(c context.Context){
	if(c==nil){
		c=context.Background()
	}
	queueName:="CreateBulkOrderSQS.fifo"
	fmt.Println(config.SqsConfig.Endpoint)
	queue,err:=sqs.NewFifoQueue(c,queueName,config.SqsConfig)
	if(err!=nil){
		panic(err.Error())
	}
	Queue=queue
	Handler:=&MyHandler{}
	consumer,err:=sqs.NewConsumer(queue,
		uint64(1), uint64(1), Handler, int64(10), int64(30), false, false,
	)
	if(err!=nil ||consumer==nil){
		panic("queue initialization error")
	}
	SConsumer=consumer
	go consumer.Start(context.Background())
	publisher:=sqs.NewPublisher(queue)
	SPublisher=publisher
	fmt.Println("queue created successfully!")
}