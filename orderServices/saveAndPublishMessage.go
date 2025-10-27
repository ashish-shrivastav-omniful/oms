package orderservices

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"oms/kafkaServices"
	"oms/models"
	// kafka "oms/utils/kafka"
	mongo "oms/utils/mongo"
	"time"

	"github.com/omniful/go_commons/pubsub"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func CreateBulkOrderInDB (validOrders []models.Orderx,c context.Context){
	fmt.Println("valid orders", validOrders)
	for _,o:=range(validOrders){
		fmt.Println("order details", o)
		fmt.Println("order id", o.OrderID)
		order:=models.Order{
			ID: bson.NewObjectID(),
			OrderId: o.OrderID,
			SellerId: o.SellerID,
			Status: o.Status,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Items: []models.OrderItem{
				{
					ItemId: o.ItemID,
					Qty: o.Quantity,
					ID: primitive.NewObjectID(),
				},
			},
		}

		fmt.Println("order", order)
		_,err:=mongo.OrderCollection.Create(c,&order)
		if(err!=nil){
			log.Println(err.Error())
		}
		req:=&models.Req{
			OrderId: o.OrderID,
			ItemId: o.ItemID,
			Quantity: o.Quantity,
		}
		jsonData,_:=json.Marshal(req)
		msg:=&pubsub.Message{
			Topic: "my-topic",
			Key:   "customer-123",
			Value: jsonData,
			Headers: map[string]string{
				"custom-header": "value",
			},
		}

		// fmt.Println("Publishing Kafka Message...", string(msg.Value))
		
		// ctx := context.WithValue(c, "request_id", "req-123")
		// err=kafka.KProducer.Publish(ctx,msg)
		// if(err!=nil){
		// 	log.Println(err.Error())
		// }
		// fmt.Println("Kafka Message Published Successfully!!")
		kafkaServices.UpdateInventory(c,msg.Value)
	}
	log.Println("Order Inserted Successfully!!")
}