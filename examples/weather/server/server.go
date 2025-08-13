package main

import (
	"context"
	"weather/nws"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "weather/forecast"
)

type weatherForecastServer struct {
	pb.UnimplementedWeatherForecastServer
}

func newServer() *weatherForecastServer {
	s := &weatherForecastServer{}
	// s.loadFeatures(*jsonDBFile)
	return s
}

func (s *weatherForecastServer) Echo(c context.Context, req *pb.ForecastRequest) (*pb.ForecastResponse, error) {
	// r := &pb.ForecastResponse{Location: req.Location}
	return nil, status.Error(codes.InvalidArgument, "nine")
	// if t {
	// 	hserver.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
	// } else {
	// 	hserver.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	// }
	// t = !t
	// return r, nil
}

func (s *weatherForecastServer) GetForecast(req *pb.ForecastRequest, stream grpc.ServerStreamingServer[pb.ForecastResponse]) error {
	client := nws.NewNWSClient()
	forecast, err := client.GetForecastForLocation(req.Location)
	if err != nil {
		return err
	}

	fcPeriods, err := getForecastPeriods(forecast)
	if err != nil {
		return err
	}

	for _, fp := range fcPeriods {
		res := &pb.ForecastResponse{Location: req.Location, ForecastPeriods: []*pb.ForecastPeriod{fp}}
		if err := stream.Send(res); err != nil {
			return err
		}
	}
	return nil
}
