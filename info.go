package kernel

import (
	"encoding/json"
)

type Consensus struct {
	Aggregator  int     `json:"aggregator"`
	Node        string  `json:"node"`
	Payee       string  `json:"payee"`
	Signer      string  `json:"signer"`
	Spaces      []int64 `json:"spaces"`
	State       string  `json:"state"`
	Timestamp   int64   `json:"timestamp"`
	Transaction string  `json:"transaction"`
	Works       []int64 `json:"works"`
}

type Graph struct {
	Consensus []Consensus          `json:"consensus"`
	Topology  uint64               `json:"topology"`
	Cache     map[string]CacheNode `json:"cache"`
}

type CacheNode struct {
	Node       string     `json:"node"`
	References References `json:"references"`
	Round      int64      `json:"round"`
	Snapshots  []Snapshot `json:"snapshots"`
	Timestamp  int64      `json:"timestamp"`
}

type Mint struct {
	Batch  int64  `json:"batch"`
	Pledge string `json:"pledge"`
	Pool   string `json:"pool"`
}

type Info struct {
	Mint  Mint  `json:"mint"`
	Graph Graph `json:"graph"`
}

func (m *MixinNetwork) GetInfo() (*Info, error) {
	b, err := m.callRPC("getinfo", []any{})
	if err != nil || b == nil {
		return nil, err
	}
	var i Info
	err = json.Unmarshal(b, &i)
	if err != nil {
		return nil, err
	}
	return &i, nil
}
