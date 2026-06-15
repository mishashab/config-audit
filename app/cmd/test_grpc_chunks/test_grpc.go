package main

import (
	"context"
	"log"
	"os"
	"time"

	"config-audit/app/internal/pb"
	"config-audit/app/pkg/config"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var TestFilePath string = "../test/test_1.json"

func main() {
	cfg := config.LoadConfig()

	conn, err := grpc.NewClient(
		cfg.GRPCServer.Host+":"+cfg.GRPCServer.Port,
		grpc.WithTransportCredentials(
			insecure.NewCredentials(),
		),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	client := pb.NewConfigCheckServiceClient(conn)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	stream, err := client.CheckFileConfig(ctx)
	if err != nil {
		log.Fatal(err)
	}

	data, err := os.ReadFile(TestFilePath)
	if err != nil {
		log.Fatal(err)
	}

	err = stream.Send(&pb.CheckFileConfigRequest{
		Chunk: data,
	})
	if err != nil {
		log.Fatal(err)
	}

	resp, err := stream.CloseAndRecv()
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("ok=%v", resp.Ok)

	for _, issue := range resp.Issues {
		log.Printf(
			"severity=%s message=%s advice=%s",
			issue.Severity,
			issue.Message,
			issue.Advice,
		)
	}
}
