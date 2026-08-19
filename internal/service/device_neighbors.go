package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/AvogadroSG1/unifi-cli/internal/domain"
)

// neighborAP mirrors the stat/rogueap payload.
//
// Note the field choice: the endpoint returns both `rssi` and `signal`, but
// `rssi` here is a 0-100 quality score rather than dBm. Only `signal` is a
// real dBm figure, so that is what is surfaced.
type neighborAP struct {
	BSSID    string `json:"bssid"`
	ESSID    string `json:"essid"`
	Band     string `json:"band"`
	Radio    string `json:"radio"`
	Channel  int    `json:"channel"`
	BW       int    `json:"bw"`
	Signal   int    `json:"signal"`
	Security string `json:"security"`
	Age      int64  `json:"age"`
}

// ListNeighbors returns neighbouring access points seen by this site's APs,
// deduplicated by BSSID.
//
// Every AP reports the same neighbours independently, so the raw payload
// contains one record per (neighbour, observing AP) pair. Deduplication keeps
// the strongest observation of each BSSID, which is the one that matters for
// judging how much a neighbour will interfere.
func (s *DeviceService) ListNeighbors(ctx context.Context, radio string) ([]domain.NeighborAP, error) {
	data, err := s.client.Get(ctx, "stat/rogueap")
	if err != nil {
		return nil, fmt.Errorf("listing neighbouring APs: %w", err)
	}

	var raw []neighborAP
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing neighbouring APs: %w", err)
	}

	strongest := make(map[string]domain.NeighborAP, len(raw))

	for _, n := range raw {
		if radio != "" && n.Radio != radio {
			continue
		}

		if existing, ok := strongest[n.BSSID]; ok && existing.Signal >= n.Signal {
			continue
		}

		strongest[n.BSSID] = domain.NeighborAP{
			BSSID:    n.BSSID,
			ESSID:    n.ESSID,
			Band:     BandLabel(n.Radio),
			Channel:  n.Channel,
			BW:       n.BW,
			Signal:   n.Signal,
			Security: n.Security,
			Age:      n.Age,
		}
	}

	neighbors := make([]domain.NeighborAP, 0, len(strongest))
	for _, n := range strongest {
		neighbors = append(neighbors, n)
	}

	// Strongest first: the interference that matters most is at the top.
	sort.Slice(neighbors, func(i, j int) bool {
		if neighbors[i].Signal != neighbors[j].Signal {
			return neighbors[i].Signal > neighbors[j].Signal
		}

		return neighbors[i].BSSID < neighbors[j].BSSID
	})

	return neighbors, nil
}

// ChannelUsage summarises how crowded each channel is, counting deduplicated
// neighbours and splitting them by how strongly they are heard. This is the
// table a channel plan is chosen from.
type ChannelUsage struct {
	Channel int `json:"channel" table:"channel"`
	Total   int `json:"total"   table:"neighbours"`
	// Strong neighbours (> -60 dBm) contend directly; medium ones (-60 to -75)
	// still cost airtime; weak ones mostly raise the noise floor.
	Strong int `json:"strong" table:"strong"`
	Medium int `json:"medium" table:"medium"`
	Weak   int `json:"weak"   table:"weak"`
}

// NonOverlapping24GHzChannels are the three 2.4 GHz channels that do not
// overlap each other, and so the only sensible choices for a channel plan.
var NonOverlapping24GHzChannels = []int{1, 6, 11}

// SummariseChannels groups deduplicated neighbours by channel.
//
// Channels in alwaysInclude appear even with no neighbours at all. Without
// that, a completely clean channel is indistinguishable from one that was
// never scanned -- and a clean channel is precisely the one worth finding.
func SummariseChannels(neighbors []domain.NeighborAP, alwaysInclude []int) []ChannelUsage {
	byChannel := make(map[int]*ChannelUsage)

	for _, channel := range alwaysInclude {
		byChannel[channel] = &ChannelUsage{Channel: channel}
	}

	for _, n := range neighbors {
		usage, ok := byChannel[n.Channel]
		if !ok {
			usage = &ChannelUsage{Channel: n.Channel}
			byChannel[n.Channel] = usage
		}

		usage.Total++

		switch {
		case n.Signal > -60:
			usage.Strong++
		case n.Signal >= -75:
			usage.Medium++
		default:
			usage.Weak++
		}
	}

	usages := make([]ChannelUsage, 0, len(byChannel))
	for _, u := range byChannel {
		usages = append(usages, *u)
	}

	sort.Slice(usages, func(i, j int) bool { return usages[i].Channel < usages[j].Channel })

	return usages
}
