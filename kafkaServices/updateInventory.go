package kafkaServices

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	// "log"
	// "net/http"
	"oms/models"

	intersrv "oms/utils/intersrv"

	"go.mongodb.org/mongo-driver/v2/bson"

	mongo "oms/utils/mongo"
	// "strconv"
	// "go.mongodb.org/mongo-driver/v2/bson"
)

type Response struct{
	Message string `json:"message"`
	// Status string `json:"status"`
}

func UpdateInventory (ctx context.Context,bytedata []byte){
	var data models.Req
	json.Unmarshal(bytedata,&data)
	url:="/inventory/update"
	resp,_:=intersrv.PostReq(context.Background(),data,url)
	fmt.Println(resp)
	// bytedaa,_:=json.Marshal(resp)
	var custResp *models.Response
	// fmt.Println(bytedaa)
	json.Unmarshal(resp.Body(),&custResp)
	fmt.Println(custResp)
	// if(resp.Status==strconv.Itoa(http.StatusOK)){
		filter := bson.D{{"orderid", data.OrderId}}
		update := bson.D{{"$set", bson.D{{"status", "new_order"}}}}
		_,err:=mongo.OrderCollection.RawUpdateOne(ctx, filter, update)
		if err != nil {
			log.Println(err.Error())
		}
	// }
}