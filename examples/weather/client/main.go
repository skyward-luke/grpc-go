// The client demonstrates how to supply an OAuth2 token for every RPC.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"time"

	pb "weather/forecast"
	"weather/util"

	"golang.org/x/oauth2"
	"google.golang.org/genproto/googleapis/type/latlng"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/oauth"
	"google.golang.org/grpc/examples/data"
	_ "google.golang.org/grpc/health"
	"google.golang.org/grpc/resolver"
	"google.golang.org/grpc/resolver/manual"
)

var addr = flag.String("addr", "localhost:50055", "the address to connect to")

var serviceConfig = `{
	"loadBalancingPolicy": "round_robin",
	"healthCheckConfig": {
		"serviceName": ""
	}
}`

func callEcho(client pb.WeatherForecastClient, opts ...grpc.CallOption) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	loc := &latlng.LatLng{Latitude: 38.13, Longitude: -78.45}
	r, err := client.Echo(ctx, &pb.ForecastRequest{Location: loc}, opts...)
	if util.InspectError(err) {
		fmt.Println("UnaryEcho: _, ", err)
	} else {
		fmt.Println("UnaryEcho: ", r.GetLocation())
	}
}

func callGetForecast(client pb.WeatherForecastClient, opts ...grpc.CallOption) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	loc := &latlng.LatLng{Latitude: 38.13, Longitude: -78.45}
	c, err := client.GetForecast(ctx, &pb.ForecastRequest{Location: loc}, opts...)
	if util.InspectError((err)) {
		log.Fatalf("failed to get forecast due to error: %v", err)
	}
	for {
		r, err := c.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("failed to receive forecast due to error: %v", err)
		}
		fmt.Println("Streaming forecast: ", r.GetForecastPeriods())
	}
}

func main() {
	flag.Parse()

	// apparently this forces the use of WithDefaultServiceConfig dialoption
	r := manual.NewBuilderWithScheme("whatever")
	r.InitialState(resolver.State{
		Addresses: []resolver.Address{
			{Addr: *addr},
			// {Addr: "localhost:50052"},
		},
	})

	// oauth.TokenSource requires the configuration of transport credentials.
	perRPC := oauth.TokenSource{TokenSource: oauth2.StaticTokenSource(fetchToken())}
	// Set up the credentials for the connection.
	creds, err := credentials.NewClientTLSFromFile(data.Path("x509/ca_cert.pem"), "x.test.example.com")
	if err != nil {
		log.Fatalf("failed to load credentials: %v", err)
	}

	opts := []grpc.DialOption{
		// See: https://godoc.org/google.golang.org/grpc#PerRPCCredentials
		grpc.WithTransportCredentials(creds),
		grpc.WithPerRPCCredentials(perRPC),
		grpc.WithResolvers(r),
		grpc.WithDefaultServiceConfig(serviceConfig),
	}

	// conn, err := grpc.NewClient(*addr, opts...)

	address := fmt.Sprintf("%s:///unused", r.Scheme())
	conn, err := grpc.NewClient(address, opts...)

	if err != nil {
		log.Fatalf("client connect error: %v", err)
	}
	defer conn.Close()

	client := pb.NewWeatherForecastClient(conn)

	// for {
	callGetForecast(client, grpc.PerRPCCredentials(perRPC))
	time.Sleep(time.Second)
	// }
}

// fetchToken simulates a token lookup and omits the details of proper token
// acquisition. For examples of how to acquire an OAuth2 token, see:
// https://godoc.org/golang.org/x/oauth2
func fetchToken() *oauth2.Token {
	return &oauth2.Token{
		AccessToken: "my-secret-token",
	}
}
