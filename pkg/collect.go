package mpopenvidu

import (
	"encoding/json"
	"errors"
	"math"
)

// 集計に必要な項目だけを読み、欠落や null と有効なゼロ値を区別する。
type sessionList struct {
	Count   *int64 `json:"numberOfElements"`
	Content []struct {
		Recording   json.RawMessage `json:"recording"`
		Connections struct {
			Count *int64 `json:"numberOfElements"`
		} `json:"connections"`
	} `json:"content"`
}

type nodeList struct {
	Count   *int64 `json:"numberOfElements"`
	Content []struct {
		Load      json.RawMessage `json:"load"`
		Connected *bool           `json:"connected"`
	} `json:"content"`
}

func (api *Api) collectSessions(stats map[string]float64) error {
	var list sessionList
	if err := api.get("sessions", &list); err != nil {
		return err
	}
	if list.Count == nil || list.Content == nil || *list.Count != int64(len(list.Content)) {
		return errors.New("sessions: invalid list")
	}
	var connections, recordings int64
	recordingKnown := true
	for _, s := range list.Content {
		count := s.Connections.Count
		if count == nil || *count < 0 || *count > math.MaxInt64-connections {
			return errors.New("sessions: invalid connection count")
		}
		connections += *count
		switch string(s.Recording) {
		case "true":
			recordings++
		case "false":
		default:
			recordingKnown = false
		}
	}
	if recordingKnown {
		stats["recording.sessions"] = float64(recordings)
	}
	stats["sessions"] = float64(*list.Count)
	stats["connections"] = float64(connections)
	stats["collection.sessions_ok"] = 1
	return nil
}

func (api *Api) collectNodes(stats map[string]float64) error {
	var list nodeList
	if err := api.get("media-nodes", &list); err != nil {
		return err
	}
	if list.Count == nil || list.Content == nil || *list.Count != int64(len(list.Content)) {
		return errors.New("media-nodes: invalid list")
	}
	var connected int64
	var maxLoad float64
	loadKnown := true
	for _, node := range list.Content {
		if node.Connected == nil {
			return errors.New("media-nodes: missing connected flag")
		}
		if *node.Connected {
			connected++
			var load *float64
			if json.Unmarshal(node.Load, &load) != nil || load == nil || *load < 0 || *load > 100 {
				loadKnown = false
			} else if *load > maxLoad {
				maxLoad = *load
			}
		}
	}
	if connected > 0 && loadKnown {
		stats["cpu.max"] = maxLoad
	}
	stats["media-nodes"] = float64(*list.Count)
	stats["nodes.connected"] = float64(connected)
	stats["nodes.disconnected"] = float64(*list.Count - connected)
	stats["collection.nodes_ok"] = 1
	return nil
}
