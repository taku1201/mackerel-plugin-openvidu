package mpopenvidu

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

const (
	emptyList       = `{"numberOfElements":0,"content":[]}`
	allDisconnected = `{"numberOfElements":2,"content":[{"connected":false},{"connected":false}]}`
)

func fetchLists(t *testing.T, sessions, nodes string) map[string]float64 {
	t.Helper()
	calls := map[string]int{}
	client := clientFunc(func(r *http.Request) (*http.Response, error) {
		calls[r.URL.Path]++
		body := sessions
		if r.URL.Path == "/media-nodes" {
			body = nodes
		}
		status := http.StatusOK
		switch body {
		case "timeout":
			return nil, context.DeadlineExceeded
		case "401":
			status = http.StatusUnauthorized
			body = emptyList
		case "503":
			status = http.StatusServiceUnavailable
			body = emptyList
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	p := OpenViduPlugin{endpointUrl: "https://example.invalid/", secret: "test-only", client: client}
	got, err := p.FetchMetrics()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(calls, map[string]int{"/sessions": 1, "/media-nodes": 1}) {
		t.Fatalf("unexpected calls: %v", calls)
	}
	return got
}

func TestIndependentCollection(t *testing.T) {
	for _, invalid := range []string{
		"timeout", "401", "503", "{", "null", "{}",
		`{"content":[]}`, `{"numberOfElements":0}`, `{"numberOfElements":null,"content":[]}`,
		`{"numberOfElements":0,"content":null}`, `{"numberOfElements":"0","content":[]}`,
		`{"numberOfElements":1,"content":[]}`, `{"numberOfElements":1,"content":[null]}`,
	} {
		t.Run(invalid, func(t *testing.T) {
			for _, tt := range []struct {
				sessions, nodes string
				want            map[string]float64
			}{
				{invalid, invalid, map[string]float64{"collection.sessions_ok": 0, "collection.nodes_ok": 0}},
				{invalid, allDisconnected, map[string]float64{
					"collection.sessions_ok": 0,
					"collection.nodes_ok":    1,
					"media-nodes":            2,
					"nodes.connected":        0,
					"nodes.disconnected":     2,
				}},
				{emptyList, invalid, map[string]float64{
					"collection.sessions_ok": 1,
					"collection.nodes_ok":    0,
					"recording.sessions":     0,
					"sessions":               0,
					"connections":            0,
				}},
			} {
				got := fetchLists(t, tt.sessions, tt.nodes)
				if !reflect.DeepEqual(got, tt.want) {
					t.Errorf("got %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestRequiredFields(t *testing.T) {
	for _, tt := range []struct{ session, node string }{
		{`{}`, `{}`},
		{`{"connections":null}`, `{"connected":null}`},
		{`{"connections":{"numberOfElements":null}}`, `{"connected":"false"}`},
		{`{"connections":{"numberOfElements":-1}}`, `{"connected":0}`},
	} {
		sessions := `{"numberOfElements":2,"content":[{"connections":{"numberOfElements":1}},` + tt.session + `]}`
		nodes := `{"numberOfElements":2,"content":[{"connected":true},` + tt.node + `]}`
		if got := fetchLists(t, sessions, nodes); !reflect.DeepEqual(got, map[string]float64{
			"collection.sessions_ok": 0,
			"collection.nodes_ok":    0,
		}) {
			t.Errorf("incomplete list produced values: %v", got)
		}
	}
}

func TestOptionalMetrics(t *testing.T) {
	for _, field := range []string{"", `,"load":null`, `,"load":"70"`, `,"load":-1`, `,"load":101`} {
		nodes := `{"numberOfElements":2,"content":[{"connected":true,"load":20},{"connected":true` + field + `}]}`
		got := fetchLists(t, emptyList, nodes)
		if _, ok := got["cpu.max"]; ok || got["nodes.connected"] != 2 || got["collection.nodes_ok"] != 1 {
			t.Errorf("invalid load %q: %v", field, got)
		}
	}
	for _, field := range []string{"", `,"recording":null`, `,"recording":"true"`, `,"recording":1`} {
		sessions := `{"numberOfElements":2,"content":[{"connections":{"numberOfElements":1},"recording":true},{"connections":{"numberOfElements":0}` + field + `}]}`
		got := fetchLists(t, sessions, emptyList)
		if _, ok := got["recording.sessions"]; ok || got["sessions"] != 2 || got["collection.sessions_ok"] != 1 {
			t.Errorf("invalid recording %q: %v", field, got)
		}
	}
	for _, load := range []string{"0", "100"} {
		nodes := `{"numberOfElements":1,"content":[{"connected":true,"load":` + load + `}]}`
		got := fetchLists(t, emptyList, nodes)
		if v, ok := got["cpu.max"]; !ok || fmt.Sprint(v) != load {
			t.Errorf("load %s: %v", load, got)
		}
	}
}
