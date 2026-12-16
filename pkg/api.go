package mpopenvidu

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const requestTimeout = 5 * time.Second

var apiClient = &http.Client{
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// エラーの原因は検査用に保持し、URL や応答データをログに出さない。
type requestError struct {
	message string
	cause   error
}

func (e *requestError) Error() string {
	if errors.Is(e.cause, context.DeadlineExceeded) {
		return e.message + ": timeout"
	}
	return e.message
}
func (e *requestError) Unwrap() error { return e.cause }

type HttpClient interface {
	Do(req *http.Request) (*http.Response, error)
}

type Api struct {
	endpointUrl string
	secret      string
	Client      HttpClient
}

func (api *Api) get(path string, dst interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, api.endpointUrl+path, nil)
	if err != nil {
		return fmt.Errorf("%s: invalid request URL", path)
	}
	req.SetBasicAuth("OPENVIDUAPP", api.secret)
	client := api.Client
	if client == nil {
		client = apiClient
	}
	res, err := client.Do(req)
	if err != nil {
		return &requestError{message: path + ": request failed", cause: err}
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: HTTP %d", path, res.StatusCode)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return &requestError{message: path + ": read response", cause: err}
	}
	if err := json.Unmarshal(body, dst); err != nil {
		return &requestError{message: path + ": decode response", cause: err}
	}
	return nil
}

func (api *Api) GetSessions() (Sessions, error) {
	var sessions Sessions
	if err := api.get("sessions", &sessions); err != nil {
		return Sessions{}, err
	}
	return sessions, nil
}

func (api *Api) GetMediaNodes() (MediaNodes, error) {
	var nodes MediaNodes
	if err := api.get("media-nodes", &nodes); err != nil {
		return MediaNodes{}, err
	}
	return nodes, nil
}

func GetSessions(endpointUrl, secret string) (Sessions, error) {
	return (&Api{endpointUrl: endpointUrl, secret: secret}).GetSessions()
}

func GetMediaNodes(endpointUrl, secret string) (MediaNodes, error) {
	return (&Api{endpointUrl: endpointUrl, secret: secret}).GetMediaNodes()
}

func (api *Api) GetConnections(sessions Sessions) int64 {
	return GetConnections(sessions)
}

func GetConnections(sessions Sessions) int64 {
	var connections int64
	for _, session := range sessions.Content {
		connections += session.Connections.Count
	}
	return connections
}
