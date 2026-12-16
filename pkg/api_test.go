package mpopenvidu

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type clientFunc func(*http.Request) (*http.Response, error)

func (f clientFunc) Do(req *http.Request) (*http.Response, error) {
	return f(req)
}

type trackedBody struct {
	io.Reader
	closed bool
}

func (b *trackedBody) Close() error {
	b.closed = true
	return nil
}

func TestFetchMetricsErrors(t *testing.T) {
	failure := errors.New("transport failed")
	for _, tt := range []struct {
		name, path     string
		transportError bool
	}{
		{"sessions request", "sessions", true},
		{"sessions JSON", "sessions", false},
		{"media nodes request", "media-nodes", true},
		{"media nodes JSON", "media-nodes", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var bodies []*trackedBody
			client := clientFunc(func(req *http.Request) (*http.Response, error) {
				data := `{"numberOfElements":1,"content":[{}]}`
				if req.URL.Path == "/"+tt.path {
					if tt.transportError {
						return nil, failure
					}
					data = "{"
				}
				body := &trackedBody{Reader: strings.NewReader(data)}
				bodies = append(bodies, body)
				return &http.Response{StatusCode: http.StatusOK, Body: body}, nil
			})
			plugin := OpenViduPlugin{endpointUrl: "https://example.invalid/", client: client}
			got, err := plugin.FetchMetrics()
			if got != nil || err == nil || !strings.Contains(err.Error(), tt.path) {
				t.Fatalf("FetchMetrics() = %v, %v; want nil and error for %s", got, err, tt.path)
			}
			if tt.transportError && !errors.Is(err, failure) {
				t.Errorf("lost transport error: %v", err)
			}
			for _, body := range bodies {
				if !body.closed {
					t.Error("response body left open")
				}
			}
		})
	}
}

func TestInvalidRequest(t *testing.T) {
	plugin := OpenViduPlugin{endpointUrl: "://", client: clientFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("invalid request sent to client")
		return nil, nil
	})}
	if got, err := plugin.FetchMetrics(); err == nil || got != nil {
		t.Fatalf("FetchMetrics() = %v, %v; want nil and error", got, err)
	}
}
