package utils

import (
	"context"

	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/omniful/go_commons/http"
	interservice_client "github.com/omniful/go_commons/interservice-client"
)

var Client *interservice_client.Client

func InitInternalServer(c context.Context){
	cnf:=interservice_client.Config{
		ClientService: "wms",
		BaseURL: "http://localhost:8080/api",
		Timeout: 5*time.Second,
	}
	client,err:=interservice_client.NewClientWithConfig(cnf)
	if(err!=nil){
		panic(err.Error())
	}
	Client=client
	fmt.Println("connected to server")
}

func GetReq(ctx context.Context, body interface{}, url string) (*resty.Response, *interservice_client.Error) {
	var result interface{}

	req := &http.Request{
		Url:  url,
		Body: body,
	}

	fmt.Printf("Request Body: %+v\n", body)

	r, _ := Client.Get(req, &result)
	fmt.Println("Raw response:", r)
	// if err != nil {
	// 	log.Println("GetReq error:", err.Errors)
	// 	return nil, err
	// }

	return r, nil
}

func PostReq(ctx context.Context, body interface{}, url string) (*resty.Response, *interservice_client.Error) {
	

	req := &http.Request{
		Url:  url,
		Body: body,
	}

	fmt.Printf("Request Body: %+v\n", body)

	r, _ := Client.Post(req, nil)
	fmt.Println("Raw response:", r)
	

	return r, nil
}
