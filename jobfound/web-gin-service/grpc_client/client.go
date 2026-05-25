package grpc_client

import (
	"log"
	"web-gin-service/config"
	"web-gin-service/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	Conn   *grpc.ClientConn
	Client proto.RecruitmentServiceClient
)

func Init() error {
	cfg := config.Load()

	var err error
	Conn, err = grpc.NewClient(cfg.GRPCAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(50*1024*1024),
			grpc.MaxCallSendMsgSize(50*1024*1024),
		),
	)
	if err != nil {
		return err
	}

	Client = proto.NewRecruitmentServiceClient(Conn)
	log.Printf("gRPC client connected to %s", cfg.GRPCAddr)
	return nil
}

func Close() {
	if Conn != nil {
		Conn.Close()
	}
}
