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
	mongo.ConnectMongo()
	newKafkaMsgHandler:=&kafka.KafkaHandler{}
	newKafkaMsgHandler.InitKafka(context.Background())
	sqs1.InitSqsQueue()
	intersrv.InitInternalServer()
	server := http.InitializeServer(":3000", 0, 0, 0, false)
	routes.GetRouter(server)
	if err := server.StartServer("oms"); err != nil {
		panic(err.Error())
	}
}