package mpopenvidu

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	mp "github.com/mackerelio/go-mackerel-plugin"
)

func TestFetchMetrics(t *testing.T) {
	for _, tt := range []struct {
		name, sessions, nodes string
		want                  map[string]float64
	}{
		{
			"empty",
			`{"numberOfElements":0,"content":[]}`,
			`{"numberOfElements":0,"content":[]}`,
			map[string]float64{
				"recording.sessions":     0,
				"sessions":               0,
				"connections":            0,
				"media-nodes":            0,
				"collection.nodes_ok":    1,
				"collection.sessions_ok": 1,
				"nodes.connected":        0,
				"nodes.disconnected":     0,
			},
		},
		{
			"idle",
			`{"numberOfElements":0,"content":[]}`,
			`{"numberOfElements":1,"content":[{"connected":true}]}`,
			map[string]float64{
				"recording.sessions":     0,
				"sessions":               0,
				"connections":            0,
				"media-nodes":            1,
				"collection.nodes_ok":    1,
				"collection.sessions_ok": 1,
				"nodes.connected":        1,
				"nodes.disconnected":     0,
			},
		},
		{
			"multiple sessions and a disconnected node",
			`{"numberOfElements":2,"content":[
    {"connections":{"numberOfElements":2},"recording":true},
    {"connections":{"numberOfElements":3},"recording":false}
   ]}`,
			`{"numberOfElements":2,"content":[{"connected":true},{"connected":false}]}`,
			map[string]float64{
				"recording.sessions":     1,
				"sessions":               2,
				"connections":            5,
				"media-nodes":            2,
				"collection.nodes_ok":    1,
				"collection.sessions_ok": 1,
				"nodes.connected":        1,
				"nodes.disconnected":     1,
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				user, pass, ok := r.BasicAuth()
				if !ok || user != "OPENVIDUAPP" || pass != "test-only" {
					t.Error("unexpected Basic authentication")
				}
				if r.Method != http.MethodGet {
					t.Errorf("method = %s", r.Method)
				}
				switch r.URL.RequestURI() {
				case "/openvidu/api/sessions":
					fmt.Fprint(w, tt.sessions)
				case "/openvidu/api/media-nodes":
					fmt.Fprint(w, tt.nodes)
				default:
					t.Errorf("unexpected request: %s", r.URL.Path)
					fmt.Fprint(w, "{}")
				}
			}))
			defer server.Close()
			plugin := OpenViduPlugin{endpointUrl: server.URL + "/openvidu/api/", secret: "test-only"}
			got, err := plugin.FetchMetrics()
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("metrics = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGraphDefinition(t *testing.T) {
	for _, tt := range []struct{ prefix, key, label string }{
		{"", "openvidu", "Openvidu"},
		{"custom", "custom", "Custom"},
	} {
		t.Run(tt.key, func(t *testing.T) {
			plugin := OpenViduPlugin{prefix: tt.prefix}
			if got := plugin.MetricKeyPrefix(); got != tt.key {
				t.Errorf("prefix = %q, want %q", got, tt.key)
			}
			want := map[string]mp.Graphs{
				"": {Label: tt.label, Unit: "integer", Metrics: []mp.Metrics{
					{Name: "sessions", Label: "sessions"},
					{Name: "connections", Label: "connections"},
					{Name: "media-nodes", Label: "media nodes"},
				}},
				"nodes": {
					Label: tt.label + " Media Nodes", Unit: mp.UnitInteger,
					Metrics: []mp.Metrics{{Name: "connected", Label: "connected"}, {Name: "disconnected", Label: "disconnected"}},
				},
				"collection": {
					Label: tt.label + " API Collection", Unit: mp.UnitInteger,
					Metrics: []mp.Metrics{{Name: "sessions_ok", Label: "sessions API success"}, {Name: "nodes_ok", Label: "media nodes API success"}},
				},
				"cpu": {
					Label: tt.label + " CPU", Unit: mp.UnitPercentage,
					Metrics: []mp.Metrics{{Name: "max", Label: "maximum CPU load"}},
				},
				"recording": {
					Label: tt.label + " Recording", Unit: mp.UnitInteger,
					Metrics: []mp.Metrics{{Name: "sessions", Label: "recording sessions"}},
				},
			}
			if got := plugin.GraphDefinition(); !reflect.DeepEqual(got, want) {
				t.Errorf("graphs = %#v, want %#v", got, want)
			}
		})
	}
}
