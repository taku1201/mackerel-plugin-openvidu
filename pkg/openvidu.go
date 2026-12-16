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
	stats := map[string]float64{"sessions_ok": 0, "nodes_ok": 0}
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
