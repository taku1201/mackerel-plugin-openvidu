package mpopenvidu

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"

	mp "github.com/mackerelio/go-mackerel-plugin"
)

func TestPluginOutput(t *testing.T) {
	if args := flag.Args(); len(args) >= 2 && args[0] == "plugin-output" {
		endpoint := args[1]
		flag.CommandLine = flag.NewFlagSet("test", flag.ExitOnError)
		os.Args = append([]string{"test", "-endpoint-url", endpoint, "-metric-key-prefix", "custom"}, args[2:]...)
		Do()
		os.Exit(0)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if user, pass, ok := r.BasicAuth(); !ok || user != "OPENVIDUAPP" || pass != "test-only" {
			t.Error("unexpected Basic authentication")
		}
		switch r.URL.Path {
		case "/openvidu/api/sessions":
			fmt.Fprint(w, `{"numberOfElements":2,"content":[
    {"connections":{"numberOfElements":2},"recording":true},
    {"connections":{"numberOfElements":3},"recording":false}
   ]}`)
		case "/openvidu/api/media-nodes":
			fmt.Fprint(w, `{"numberOfElements":3,"content":[
    {"connected":true,"load":20},
    {"connected":true,"load":70.5},
    {"connected":false,"load":90}
   ]}`)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
		}
	}))
	defer server.Close()
	path := writeSecret(t, "test-only\r\n")
	run := func(meta string, auth ...string) string {
		t.Helper()
		cmd := pluginCommand(server.URL+"/openvidu/api", auth...)
		cmd.Env = append(os.Environ(), "MACKEREL_AGENT_PLUGIN_META="+meta)
		out, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(out))
	}
	var def mp.GraphDef
	meta := strings.TrimPrefix(run("1", "-secret-file", path), "# mackerel-agent-plugin\n")
	if err := json.Unmarshal([]byte(meta), &def); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"custom.sessions": "2", "custom.recording.sessions": "1", "custom.connections": "5",
		"custom.media-nodes": "3", "custom.nodes.connected": "2", "custom.nodes.disconnected": "1",
		"custom.collection.nodes_ok": "1", "custom.collection.sessions_ok": "1", "custom.cpu.max": "70.500000",
	}
	seen := map[string]bool{}
	for group, graph := range def.Graphs {
		for _, metric := range graph.Metrics {
			key := group + "." + metric.Name
			if seen[key] || want[key] == "" {
				t.Fatalf("unexpected definition %q", key)
			}
			seen[key] = true
		}
	}
	if len(seen) != len(want) {
		t.Fatalf("missing definitions: %v", seen)
	}
	for _, auth := range [][]string{{"-secret-file", path}, {"-secret", "test-only"}} {
		got := map[string]string{}
		output := run("", auth...)
		for _, line := range strings.Split(output, "\n") {
			fields := strings.Split(line, "\t")
			if len(fields) != 3 || got[fields[0]] != "" {
				t.Fatalf("invalid or duplicate metric: %q", line)
			}
			got[fields[0]] = fields[1]
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func pluginCommand(endpoint string, auth ...string) *exec.Cmd {
	args := []string{"-test.run=^TestPluginOutput$", "--", "plugin-output", endpoint}
	return exec.Command(os.Args[0], append(args, auth...)...)
}
