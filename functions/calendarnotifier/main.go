package calendarnotifier

import (
	"context"
	"fmt"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

func Handler(ctx context.Context, request events.SQSEvent) error {
	for _, record := range request.Records {
		fmt.Println(record)
	}
	return nil
}

func main() {
	lambda.Start(Handler)
}
