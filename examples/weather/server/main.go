package main

import (
	"flag"
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/examples/data"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"

	healthgrpc "google.golang.org/grpc/health/grpc_health_v1"

	pb "weather/forecast"
)

var (
	errMissingMetadata = status.Errorf(codes.InvalidArgument, "missing metadata")
	errInvalidToken    = status.Errorf(codes.Unauthenticated, "invalid token")
)

var (
	tls      = flag.Bool("tls", false, "Connection uses TLS if true, else plain TCP")
	certFile = flag.String("cert_file", "", "TLS cert file")
	keyFile  = flag.String("key_file", "", "TLS key file")
	// jsonDBFile = flag.String("json_db_file", "", "A json file containing a list of features")
	port = flag.Int("port", 50055, "server port")
)

var hserver *health.Server

func main() {
	flag.Parse()

	lis, err := net.Listen("tcp", fmt.Sprintf("localhost:%d", *port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// TODO: add stream interceptor
	opts := []grpc.ServerOption{
		// grpc.UnaryInterceptor(ensureValidToken),
	}

	if *tls {
		if *certFile == "" {
			*certFile = data.Path("x509/server_cert.pem")
		}
		if *keyFile == "" {
			*keyFile = data.Path("x509/server_key.pem")
		}
		creds, err := credentials.NewServerTLSFromFile(*certFile, *keyFile)
		if err != nil {
			log.Fatalf("Failed to generate server credentials: %v", err)
		}

		// TODO: add stream interceptor
		opts = []grpc.ServerOption{
			// The following grpc.ServerOption adds an interceptor for all unary
			// RPCs. To configure an interceptor for streaming RPCs, see:
			// https://godoc.org/google.golang.org/grpc#StreamInterceptor
			grpc.UnaryInterceptor(ensureValidToken),
			grpc.StreamInterceptor(streamInterceptor),
			// Enable TLS for all incoming connections.
			grpc.Creds(creds),
		}
	}

	// Create grpc server
	s := grpc.NewServer(opts...)
	hserver = health.NewServer()
	healthgrpc.RegisterHealthServer(s, hserver)
	pb.RegisterWeatherForecastServer(s, newServer())
	reflection.Register(s)
	log.Printf("server listening at %v", lis.Addr())

	// sleep := time.Second * 5
	// go func() {
	// 	// asynchronously inspect dependencies and toggle serving status as needed
	// 	next := healthpb.HealthCheckResponse_SERVING

	// 	for {
	// 		fmt.Println(next)
	// 		hserver.SetServingStatus("", next)

	// 		if next == healthpb.HealthCheckResponse_SERVING {
	// 			next = healthpb.HealthCheckResponse_NOT_SERVING
	// 		} else {
	// 			next = healthpb.HealthCheckResponse_SERVING
	// 		}

	// 		time.Sleep(sleep)
	// 	}
	// }()

	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
