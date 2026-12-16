package mpopenvidu

import (
	"errors"
	"math"
)

// 集計に必要な項目だけを読み、欠落や null と有効なゼロ値を区別する。
type sessionList struct {
	Count   *int64 `json:"numberOfElements"`
	Content []struct {
		Connections struct {
			Count *int64 `json:"numberOfElements"`
		} `json:"connections"`
	} `json:"content"`
}

type nodeList struct {
	Count   *int64 `json:"numberOfElements"`
	Content []struct {
		Connected *bool `json:"connected"`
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
	var connections int64
	for _, s := range list.Content {
		count := s.Connections.Count
		if count == nil || *count < 0 || *count > math.MaxInt64-connections {
			return errors.New("sessions: invalid connection count")
		}
		connections += *count
	}
	stats["sessions"] = float64(*list.Count)
	stats["connections"] = float64(connections)
	stats["sessions_ok"] = 1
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
	for _, node := range list.Content {
		if node.Connected == nil {
			return errors.New("media-nodes: missing connected flag")
		}
		if *node.Connected {
			connected++
		}
	}
	stats["media-nodes"] = float64(*list.Count)
	stats["connected"] = float64(connected)
	stats["disconnected"] = float64(*list.Count - connected)
	stats["nodes_ok"] = 1
	return nil
}
