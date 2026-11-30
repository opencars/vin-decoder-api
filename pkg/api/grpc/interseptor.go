package grpc

import (
	"context"
	"encoding/json"
	"runtime/debug"

	"github.com/opencars/seedwork/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RequestLoggingInterceptor write request body to logs.
func RequestLoggingInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	log := logger.WithFields(logger.Fields{
		"method": info.FullMethod,
	})

	reqBody, err := json.Marshal(req)
	if err != nil {
		log.Errorf("failed to unmarshal request: %s", err)
		return nil, err
	}

	log.Debugf("start handling new request: %s", reqBody)

	return handler(ctx, req)
}

// RecoveryInterceptor turns a handler panic into an Internal error instead of crashing the process.
func RecoveryInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp interface{}, err error) {
	defer func() {
		if r := recover(); r != nil {
			logger.WithFields(logger.Fields{
				"method": info.FullMethod,
			}).Errorf("panic: %v\n%s", r, debug.Stack())

			err = status.Errorf(codes.Internal, "internal error")
		}
	}()

	return handler(ctx, req)
}
