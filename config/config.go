package config

import (
	"time"

	"github.com/omniful/go_commons/db/nosql/mongodm"
	"github.com/omniful/go_commons/sqs"
)

var SqsQueueUrl string = "http://sqs.us-east-1.localhost.localstack.cloud:4566/000000000000/CreateBulkOrderSQS.fifo"

var MongoCfg mongodm.Config= mongodm.Config{
    Database:        "myapp",
    URI:             "mongodb://localhost:27017",
    ReadPreference:  mongodm.ReadPrefPrimary, // Type-safe enum values
    DefaultTimeout:  10 * time.Second,
    MaxPoolSize:     10,
    MinPoolSize:     1,
    MaxConnIdleTime: 5 * time.Minute,
}


var SqsConfig *sqs.Config = &sqs.Config{
    Account: "000000000000",
    Region: "us-east-1",
    Endpoint: "http://localhost:4566", 
    
}