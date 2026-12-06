package requesttimeout

import "time"

type RequestTimeout struct {
	defaultTimeout time.Duration
	handlersConfig map[string]handlerConfig
}

type handlerConfig struct {
	enabled bool
	timeout time.Duration
}

func NewRequestTimeout(config Config) *RequestTimeout {
	requestTimeout := &RequestTimeout{
		handlersConfig: map[string]handlerConfig{},
		defaultTimeout: config.DefaultTimeout,
	}

	for _, h := range config.Handlers {
		if !h.Enabled {
			continue
		}
		requestTimeout.handlersConfig[h.Method] = handlerConfig{
			timeout: h.Timeout,
			enabled: h.Enabled,
		}
	}

	return requestTimeout
}
