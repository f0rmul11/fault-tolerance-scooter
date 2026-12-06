package requesttimeout

import (
	"context"
	"time"

	"google.golang.org/grpc"
)

const MaxDuration = 5 * time.Second

func (r *RequestTimeout) UnaryClientInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		timeout := r.defaultTimeout
		if timeout <= 0 {
			timeout = MaxDuration
		}

		if config, ok := r.handlersConfig[method]; ok && config.timeout > 0 {
			timeout = config.timeout
		}

		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()

		return invoker(ctx, method, req, reply, cc, opts...)
	}
}
