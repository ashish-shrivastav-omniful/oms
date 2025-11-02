package main

import (
	"context"
	"oms/routes"
	intersrv "oms/utils/intersrv"
	kafka "oms/utils/kafka"
	mongo "oms/utils/mongo"
	sqs1 "oms/utils/sqs"

	"github.com/omniful/go_commons/http"
)


func main (){
	ctx:=context.Background()
	mongo.ConnectMongo(ctx)
	mongo.Ctx=ctx
	newSQSMsgHandler:=&sqs1.MyHandler{}
	newKafkaMsgHandler:=&kafka.KafkaHandler{}
	newKafkaMsgHandler.InitKafka(ctx)
	newSQSMsgHandler.InitSqsQueue(ctx)
	intersrv.InitInternalServer(ctx)
	server := http.InitializeServer(":3000", 0, 0, 0, false)
	routes.GetRouter(server)
	if err := server.StartServer("oms"); err != nil {
		panic(err.Error())
	}
}