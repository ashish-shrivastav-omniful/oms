package controllers

import (
	"context"
	// "encoding/json"
	"fmt"
	"strconv"
	"time"

	// "oms/services"
	mongo "oms/utils/mongo"

	sqs1 "oms/utils/sqs"

	"github.com/gin-gonic/gin"
	"github.com/omniful/go_commons/db/nosql/mongodm/collection"
	"github.com/omniful/go_commons/sqs"
)

// var Ctx context.Context=mongo.Ctx
func ViewOrders(c *gin.Context){
	seller_id:=c.Query("sellerid")
	if(seller_id==""){
		c.JSON(400,gin.H{
			"message":"seller id is required",
			"error":"missing sellerid",
		})
		return
	}
	scope:=mongo.OrderCollection.WhereCond(collection.Filter{"sellerid": seller_id})
	orders,err:=scope.Fetch(context.Background(),nil)
	if(err!=nil){
		c.JSON(400,gin.H{
			"message":"failed fetching orders from db",
		})
		return
	}
	fmt.Println(orders)
	c.JSON(200,orders)
}

func CreateOrder(c *gin.Context){
	address:=c.Query("address")
	if(address==""){
		c.JSON(400,gin.H{
			"message":"address is required",
			"error":"missing address",
		})
		return
	}
	
	message := sqs.Message{
		GroupId:         "group-1",
		Value:           []byte(address),
		ReceiptHandle:   "group-1",
		DeduplicationId: strconv.FormatUint(uint64(time.Now().UnixNano()), 10),
		Headers: 	  map[string]string{"attribute1": "value1"},
	}
	ctx := c.Request.Context() // from gin
if ctx == nil {
    ctx = context.Background()
}
if err := sqs1.SPublisher.Publish(ctx, &message); err != nil {
		c.JSON(400,gin.H{
			"message":"failed to publish message",
			"error":err.Error(),
		})
		return
}
	
	// services.CreateBulkOrder(address,ctx)
	c.JSON(200,gin.H{
		"message":"success",
	})
}