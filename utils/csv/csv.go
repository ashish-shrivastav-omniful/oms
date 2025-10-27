package utils

import (
	"context"
	"log"

	"github.com/omniful/go_commons/csv"
)



type Data []map[string]string

func ParseCSV(filePath string,c context.Context)[]map[string]string{
	csvreader,err:=csv.NewCommonCSV(
		csv.WithBatchSize(1000),
		csv.WithSource(csv.Local),
		csv.WithLocalFileInfo(filePath),
	)
	if(err!=nil){
		log.Println(err.Error())
	}
	err=csvreader.InitializeReader(c)
	if(err!=nil){
		log.Println(err.Error())
	}
	var data Data
	for !csvreader.IsEOF(){
		records,err := csvreader.ReadNextBatch()
		if err!=nil {
			log.Println(err.Error())
		}
		var batchData Data
		var headers csv.Headers = []string{"sno", "seller_id", "order_id", "item_id", "quantity", "status"}
		records.Unmarshal(headers,&batchData)
		log.Println(batchData)
		data=append(data, batchData...)
	}
	return data
}