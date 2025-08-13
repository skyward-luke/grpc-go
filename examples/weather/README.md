# Develop

## Protoc

protoc --go_out=./forecast --go_opt=paths=source_relative     --go-grpc_out=./forecast --go-grpc_opt=paths=source_relative -Iforecast/ forecast.proto

## Run Server

go run ./server/ -tls

## Run Client

./gcurl.sh \
-d '{"location": {"latitude": 38.0302, "longitude": -78.4769}}' \
127.0.0.1:50055 \
forecast.WeatherForecast.GetForecast

### Grpcurl teaser

-  describe or list services

./gcurl.sh \
127.0.0.1:50055 describe # or list

- describe service

./gcurl.sh \
127.0.0.1:50055 describe forecast.WeatherForecast

- describe message

./gcurl.sh \
127.0.0.1:50055 describe forecast.ForecastResponse
