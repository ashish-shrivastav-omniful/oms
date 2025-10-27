setup:
    export LOCAL_SQS_ENDPOINT=http://localhost:4566
    export AWS_ACCESS_KEY_ID=test
    export AWS_SECRET_ACCESS_KEY=test
    export AWS_SESSION_TOKEN=test
    export AWS_REGION=us-east-1
    aws --endpoint-url=http://localhost:4566 sqs create-queue --queue-name CreateBulkOrderSQS.fifo --attributes FifoQueue=true,ContentBasedDeduplication=true
    docker exec -it kafka01 /opt/kafka/bin/kafka-topics.sh --create \ --topic my-topic \ --bootstrap-server localhost:9092 \ --partitions 1 \ --replication-factor 1
.PHONY: setup



