.PHONY: setup sqsQueue kafkaTopic

setup:
    export AWS_ACCESS_KEY_ID=test \
    export AWS_SECRET_ACCESS_KEY=test \
    export AWS_SESSION_TOKEN=test \
    export AWS_REGION=us-east-1 \
    export LOCAL_SQS_ENDPOINT=http://localhost:4566
sqsQueue:
	# Running commands sequentially in the same shell using semicolon (;) and backslash (\)
	aws --endpoint-url=http://localhost:4566 \
	sqs create-queue --queue-name CreateBulkOrderSQS.fifo --attributes FifoQueue=true,ContentBasedDeduplication=true

kafkaTopic:
	docker exec kafka01 /opt/kafka/bin/kafka-topics.sh --bootstrap-server localhost:9092 --create --if-not-exists --topic my-topic --partitions 1 --replication-factor 1