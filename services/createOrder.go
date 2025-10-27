package services

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"oms/models"
	orderservices "oms/orderServices"

	intersrv "oms/utils/intersrv"

	csv1 "oms/utils/csv"

	"os"
)




func CreateBulkOrder(filePath string,c context.Context){
	data:=csv1.ParseCSV(filePath,c)
	url:="/sku/verify"
	resp,_:=intersrv.PostReq(c,data,url)
	fmt.Println(resp)
	// bytedaa,_:=json.Marshal(resp)
	var custResp *models.OrderResponse
	// fmt.Println(bytedaa)
	if err:=json.Unmarshal(resp.Body(),&custResp);err!=nil{
		log.Println("error---",err.Error())
		return
	}

	fmt.Println(custResp)
	fmt.Println("saving orders to db and publishing kafka messages")
	orderservices.CreateBulkOrderInDB(custResp.ValidOrders,c)
	err:=appendToCSV("./failed_orders.csv",custResp.MissingOrders)
	if(err!=nil){
		log.Println(err.Error())
		return
	}
	
	log.Println("CSV file written successfully!!")
}

func appendToCSV(filePath string, orders []models.Orderx)error{
	file,err:=os.OpenFile(filePath, os.O_APPEND|os.O_WRONLY, os.ModeAppend)
	if(err!=nil){
		return err
	}
	defer file.Close()
	writer:=csv.NewWriter(file)
	defer writer.Flush()
	for _,o:=range(orders){
		if err:=writer.Write([]string{o.SNo,o.SellerID,o.OrderID,o.ItemID,o.Quantity,o.Status});err!=nil{
			return err
		}
	}
	return nil
}