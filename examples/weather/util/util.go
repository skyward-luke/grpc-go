package util

import (
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Based on grpc error handling from: https://github.com/grpc/grpc-go/blob/master/Documentation/anti-patterns.md#example-handling-errors-from-an-rpc
// Returns true if err != nil
func InspectError(err error) bool {
	if err != nil {
		if status, ok := status.FromError(err); ok {
			// Handle the error based on its status code
			if status.Code() == codes.NotFound {
				log.Println("⚠ Requested resource not found")
			} else {
				log.Printf("⚠ RPC error: %v [%s]", status.Message(), status.Code())
			}
		} else {
			// Handle non-RPC errors
			log.Printf("⚠ Non-RPC error: %v", err)
		}
		return true
	}
	return false
}
