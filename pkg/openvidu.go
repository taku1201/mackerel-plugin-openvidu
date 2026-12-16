package mpopenvidu

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"regexp"
	"strings"

	mp "github.com/mackerelio/go-mackerel-plugin"
)

type OpenViduPlugin struct {
	prefix      string
	endpointUrl string
	secret      string
	client      HttpClient
}

func (p OpenViduPlugin) FetchMetrics() (map[string]float64, error) {
	endpoint, err := url.Parse(p.endpointUrl)
	if err != nil || endpoint.Hostname() == "" || (endpoint.Scheme != "http" && endpoint.Scheme != "https") || p.secret == "" {
		return nil, errors.New("invalid OpenVidu configuration")
	}
	api := Api{endpointUrl: p.endpointUrl, secret: p.secret, Client: p.client}
	stats := map[string]float64{"collection.sessions_ok": 0, "collection.nodes_ok": 0}
	if err := api.collectSessions(stats); err != nil {
		log.Print(err)
	}
	if err := api.collectNodes(stats); err != nil {
		log.Print(err)
	}
	return stats, nil
}

func (p OpenViduPlugin) GraphDefinition() map[string]mp.Graphs {
	labelPrefix := strings.Title(p.MetricKeyPrefix())
	var graphdef = map[string]mp.Graphs{
		"": {
			Label: labelPrefix,
			Unit:  "integer",
			Metrics: []mp.Metrics{
				{Name: "sessions", Label: "sessions", Diff: false, Stacked: false},
				{Name: "connections", Label: "connections", Diff: false, Stacked: false},
				{Name: "media-nodes", Label: "media nodes", Diff: false, Stacked: false},
			},
		},
		"nodes": {
			Label: labelPrefix + " Media Nodes",
			Unit:  mp.UnitInteger,
			Metrics: []mp.Metrics{
				{Name: "connected", Label: "connected"},
				{Name: "disconnected", Label: "disconnected"},
			},
		},
		"collection": {
			Label: labelPrefix + " API Collection",
			Unit:  mp.UnitInteger,
			Metrics: []mp.Metrics{
				{Name: "sessions_ok", Label: "sessions API success"},
				{Name: "nodes_ok", Label: "media nodes API success"},
			},
		},
		"cpu": {
			Label:   labelPrefix + " CPU",
			Unit:    mp.UnitPercentage,
			Metrics: []mp.Metrics{{Name: "max", Label: "maximum CPU load"}},
		},
		"recording": {
			Label:   labelPrefix + " Recording",
			Unit:    mp.UnitInteger,
			Metrics: []mp.Metrics{{Name: "sessions", Label: "recording sessions"}},
		},
	}
	return graphdef
}

func (p OpenViduPlugin) MetricKeyPrefix() string {
	if p.prefix == "" {
		p.prefix = "openvidu"
	}
	return p.prefix
}

func Do() {
	var (
		optPrefix      = flag.String("metric-key-prefix", "", "Metric key prefix")
		optEndpointUrl = flag.String("endpoint-url", "", "API Endpoint URL")
		optSecret      = flag.String("secret", "", "OpenVidu Secret")
		optSecretFile  = flag.String("secret-file", "", "File containing the OpenVidu secret")
	)
	r := regexp.MustCompile("https?://(.*)/openvidu/api/?")
	flag.Parse()
	var direct, fromFile bool
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "secret":
			direct = true
		case "secret-file":
			fromFile = true
		}
	})
	if direct == fromFile {
		fmt.Fprintln(os.Stderr, "specify exactly one of -secret or -secret-file")
		os.Exit(1)
	}
	secret := *optSecret
	if fromFile {
		var err error
		secret, err = readSecretFile(*optSecretFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if secret == "" {
		fmt.Fprintln(os.Stderr, "OpenVidu secret is empty")
		os.Exit(1)
	}
	if !r.MatchString(*optEndpointUrl) {
		flag.Usage()
		fmt.Println("Endpoint URL format is invalid")
		os.Exit(1)
	}
	if !strings.HasSuffix(*optEndpointUrl, "/") {
		*optEndpointUrl = *optEndpointUrl + "/"
	}
	plugin := OpenViduPlugin{
		prefix:      *optPrefix,
		endpointUrl: *optEndpointUrl,
		secret:      secret,
	}
	if os.Getenv("MACKEREL_AGENT_PLUGIN_META") != "" {
		mp.NewMackerelPlugin(plugin).OutputDefinitions()
		return
	}
	mp.NewMackerelPlugin(valuePlugin{plugin}).OutputValues()
}

// go-mackerel-plugin は値をメトリクス名だけで検索する。
// 値を出力するときだけグラフ名を含め、sessions と recording.sessions を区別する。
type valuePlugin struct{ OpenViduPlugin }

func (p valuePlugin) GraphDefinition() map[string]mp.Graphs {
	var values mp.Graphs
	for group, graph := range p.OpenViduPlugin.GraphDefinition() {
		for _, metric := range graph.Metrics {
			if group != "" {
				metric.Name = group + "." + metric.Name
			}
			values.Metrics = append(values.Metrics, metric)
		}
	}
	return map[string]mp.Graphs{"": values}
}
