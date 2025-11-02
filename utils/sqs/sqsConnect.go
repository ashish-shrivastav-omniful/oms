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
	fmt.Println("handling single message...",string(msg.Value))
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


func (h *MyHandler)InitSqsQueue(c context.Context){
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
	publisher:=sqs.NewPublisher(queue)
	
	consumer,err:=sqs.NewConsumer(queue,
		uint64(1), uint64(1), h, int64(1), int64(15), false, false,
	)
	if(err!=nil ||consumer==nil){
		panic("queue initialization error")
	}
	SConsumer=consumer
	go func (){
		fmt.Println("Starting SQS Consumer...")
		
		consumer.Start(c)
	}()

	SPublisher=publisher
	fmt.Println("queue created successfully!")
}