package mpopenvidu

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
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

func TestAPIErrors(t *testing.T) {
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
			api := Api{endpointUrl: "https://example.invalid/", Client: client}
			var err error
			if tt.path == "sessions" {
				_, err = api.GetSessions()
			} else {
				_, err = api.GetMediaNodes()
			}
			if err == nil || !strings.Contains(err.Error(), tt.path) || strings.Contains(err.Error(), failure.Error()) {
				t.Fatalf("unexpected API error: %v", err)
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
	plugin := OpenViduPlugin{secret: "test-only", endpointUrl: "://", client: clientFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("invalid request sent to client")
		return nil, nil
	})}
	if got, err := plugin.FetchMetrics(); err == nil || got != nil {
		t.Fatalf("FetchMetrics() = %v, %v; want nil and error", got, err)
	}
}

func TestHTTPStatus(t *testing.T) {
	for _, status := range []int{201, 204, 302, 401, 500, 503} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/redirect" {
					t.Error("redirect followed")
					return
				}
				w.Header().Set("Location", "/redirect")
				w.WriteHeader(status)
				if status != 204 {
					fmt.Fprint(w, `{"numberOfElements":0,"content":[],"message":"private"}`)
				}
			}))
			defer server.Close()
			api := Api{endpointUrl: server.URL + "/"}
			_, sessionsErr := api.GetSessions()
			_, nodesErr := api.GetMediaNodes()
			for path, err := range map[string]error{"sessions": sessionsErr, "media-nodes": nodesErr} {
				if err == nil || err.Error() != fmt.Sprintf("%s: HTTP %d", path, status) {
					t.Errorf("%s: unexpected error %v", path, err)
				}
			}
		})
	}
}

func TestRequestTimeout(t *testing.T) {
	for _, path := range []string{"sessions", "media-nodes"} {
		path := path
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if path == "media-nodes" {
					w.WriteHeader(http.StatusOK)
					w.(http.Flusher).Flush()
				}
				select {
				case <-r.Context().Done():
				case <-time.After(8 * time.Second):
					t.Error("request not cancelled")
				}
			}))
			defer server.Close()
			api := Api{endpointUrl: server.URL + "/"}
			var err error
			if path == "sessions" {
				_, err = api.GetSessions()
			} else {
				_, err = api.GetMediaNodes()
			}
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("expected timeout, got %v", err)
			}
		})
	}
}
