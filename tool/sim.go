package main

// Talks to the local WoWSims server (wowsimforever.exe), the same calls the sim's own page makes.

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"

	pb "simline/proto"

	"google.golang.org/protobuf/proto"
)

type simClient struct {
	url  string
	http *http.Client
}

func newSimClient(url string) *simClient {
	// Never through a proxy: the server is on this computer.
	return &simClient{url: url, http: &http.Client{Transport: &http.Transport{Proxy: nil}}}
}

func (c *simClient) get(path string) ([]byte, error) {
	resp, err := c.http.Get(c.url + path)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", path, resp.Status)
	}
	return io.ReadAll(resp.Body)
}

func (c *simClient) call(path string, in, out proto.Message) error {
	body, err := proto.Marshal(in)
	if err != nil {
		return err
	}
	resp, err := c.http.Post(c.url+path, "application/x-protobuf", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", path, resp.Status)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	return proto.Unmarshal(data, out)
}

type measured struct {
	avg  float64
	diff float64 // against the baseline, in percent of it
	err  float64 // standard error of diff, in percent
}

// Ranks sets against base on one metric. The result is in the order of sets.
func (c *simClient) rank(base *pb.RaidSimRequest, sets []*pb.EquipmentSpec, metric pb.PrecisionMetric, targetErr float64) (measured, []measured, error) {
	req := &pb.BulkSimRequest{
		RequestId:      fmt.Sprintf("simline-%d", time.Now().UnixNano()),
		BaseRequest:    base,
		RankToBaseline: true,
		RankingMetric:  metric,
	}
	base.SimOptions = &pb.SimOptions{RandomSeed: 20261224, Precision: &pb.SimPrecision{TargetErrorPct: targetErr, MaxIterationMultiplier: 10}}
	for i, s := range sets {
		req.Candidates = append(req.Candidates, &pb.BulkGearCandidate{Index: int32(i), Gear: s})
	}
	id := &pb.AsyncAPIResult{}
	if err := c.call("/bulkSimAsync?requestId="+req.RequestId, req, id); err != nil {
		return measured{}, nil, err
	}
	deadline := time.Now().Add(30 * time.Minute)
	for {
		p := &pb.ProgressMetrics{}
		if err := c.call("/asyncProgress", id, p); err != nil {
			return measured{}, nil, err
		}
		if r := p.FinalBulkSimResult; r != nil {
			if r.Error != nil && r.Error.Message != "" {
				return measured{}, nil, fmt.Errorf("Sim: %s", firstLine(r.Error.Message))
			}
			b := r.GetBaseline().GetDpsMetrics().GetAvg()
			if b == 0 {
				return measured{}, nil, fmt.Errorf("Sim lieferte 0 für das Ausgangsset")
			}
			out := make([]measured, len(sets))
			for _, t := range r.TopResults {
				if int(t.CandidateIndex) < len(out) {
					out[t.CandidateIndex] = measured{t.GetDpsMetrics().GetAvg(), 100 * t.PairedDiffToBaseline / b, 100 * t.PairedErrorToBaseline / b}
				}
			}
			return measured{avg: b}, out, nil
		}
		if time.Now().After(deadline) {
			return measured{}, nil, fmt.Errorf("Sim antwortet nicht mehr")
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// Health of the player in the set.
func (c *simClient) health(base *pb.RaidSimRequest, set *pb.EquipmentSpec) (float64, error) {
	raid := proto.Clone(base.Raid).(*pb.Raid)
	raid.Parties[0].Players[0].Equipment = set
	res := &pb.ComputeStatsResult{}
	if err := c.call("/computeStats", &pb.ComputeStatsRequest{Raid: raid, Encounter: base.Encounter, SkipRotation: true}, res); err != nil {
		return 0, err
	}
	if res.ErrorResult != "" {
		return 0, fmt.Errorf("Sim: %s", firstLine(res.ErrorResult))
	}
	st := res.GetRaidStats().GetParties()[0].GetPlayers()[0].GetFinalStats().GetStats()
	if int(pb.Stat_StatHealth) >= len(st) {
		return 0, fmt.Errorf("keine Gesundheit in der Antwort")
	}
	return st[pb.Stat_StatHealth], nil
}
