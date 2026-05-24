package main

import (
	"github.com/aws/aws-lambda-go/lambda"
	shortener "github.com/example/urlshortener/internal"
)

func main() {
	h, err := shortener.NewHandler()
	if err != nil {
		panic(err)
	}
	lambda.Start(h.Handle)
}
