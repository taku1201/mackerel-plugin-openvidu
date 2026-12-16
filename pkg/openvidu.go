package mpopenvidu

import (
	"flag"
	"fmt"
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
	api := Api{endpointUrl: p.endpointUrl, secret: p.secret, Client: p.client}
	sessions, err := api.GetSessions()
	if err != nil {
		return nil, err
	}
	nodes, err := api.GetMediaNodes()
	if err != nil {
		return nil, err
	}
	return map[string]float64{
		"sessions":    float64(sessions.Count),
		"connections": float64(GetConnections(sessions)),
		"media-nodes": float64(nodes.Count),
	}, nil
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
	)
	r := regexp.MustCompile("https?://(.*)/openvidu/api/?")
	flag.Parse()
	if *optSecret == "" {
		flag.Usage()
		fmt.Println("OpenVidu secret is empty")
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
	mp.NewMackerelPlugin(&OpenViduPlugin{
		prefix:      *optPrefix,
		endpointUrl: *optEndpointUrl,
		secret:      *optSecret,
	}).Run()
}
