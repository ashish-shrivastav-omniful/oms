setup:
    export LOCAL_SQS_ENDPOINT=http://localhost:4566
    export AWS_ACCESS_KEY_ID=test
    export AWS_SECRET_ACCESS_KEY=test
    export AWS_SESSION_TOKEN=test
    export AWS_REGION=us-east-1
    aws --endpoint-url=http://localhost:4566 sqs create-queue --queue-name CreateBulkOrderSQS.fifo --attributes FifoQueue=true,ContentBasedDeduplication=true
    
.PHONY: setup



