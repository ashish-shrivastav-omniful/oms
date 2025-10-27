package utils

import (
	"context"
	"fmt"
	"oms/config"
	"oms/models"

	"github.com/omniful/go_commons/db/nosql/mongodm"
	"github.com/omniful/go_commons/db/nosql/mongodm/collection"
)
var OrderCollection *collection.Collection[*models.Order]
var Ctx context.Context
func ConnectMongo(){
	db:=mongodm.NewDatabase(config.MongoCfg)
	orderCollection,err:=collection.NewCollection[*models.Order](db, &collection.Options{
        CollectionName: "orders",})
	if(err!=nil){
		panic(err.Error())
	}
	OrderCollection=orderCollection
	Ctx=context.Background()
	fmt.Println("mongodb connected")
}