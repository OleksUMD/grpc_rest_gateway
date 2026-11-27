package main

import (
	"context"
	"flag"
	"log"
	"net/http"

	bankgw "github.com/OleksUMD/proto-example/protogen/gateway/go/proto/bank"
	hellogw "github.com/OleksUMD/proto-example/protogen/gateway/go/proto/hello"
	reslgw "github.com/OleksUMD/proto-example/protogen/gateway/go/proto/resiliency"
	"github.com/golang/glog"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	_ "google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

var grpcServerEndpoint = flag.String("grpc-server-endpoint", "localhost:8787", "gRPC server endpoint")

func run() error {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	mux := runtime.NewServeMux()
	tlsCreds, err := credentials.NewClientTLSFromFile("certs/ca.crt", "localhost")
	if err != nil {
		log.Println("Failed to intialize TSL credentials", err)
		tlsCreds = insecure.NewCredentials()
	}

	opts := []grpc.DialOption{grpc.WithTransportCredentials(tlsCreds)}
	if err := hellogw.RegisterHelloServiceHandlerFromEndpoint(ctx, mux, *grpcServerEndpoint, opts); err != nil {
		return err
	}
	if err := reslgw.RegisterResiliencyServiceHandlerFromEndpoint(ctx, mux, *grpcServerEndpoint, opts); err != nil {
		return err
	}
	if err := bankgw.RegisterBankServiceHandlerFromEndpoint(ctx, mux, *grpcServerEndpoint, opts); err != nil {
		return err
	}
	return http.ListenAndServe(":8081", mux)
}

func main() {
	flag.Parse()
	defer glog.Flush()
	if err := run(); err != nil {
		glog.Fatal(err)
	}
}
