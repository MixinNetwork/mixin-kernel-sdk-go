package kernel

import "encoding/json"

type Node struct {
	ID          string `json:"id"`
	Payee       string `json:"payee"`
	Signer      string `json:"signer"`
	State       string `json:"state"`
	Timestamp   int64  `json:"timestamp"`
	Transaction string `json:"transaction"`
}

func (m *MixinNetwork) ListAllNodes() ([]*Node, error) {
	b, err := m.callRPC("listallnodes", []any{0, false})
	if err != nil || b == nil {
		return nil, err
	}
	var n []*Node
	err = json.Unmarshal(b, &n)
	return n, err
}

type Reference struct {
	External string `json:"external"`
	Self     string `json:"self"`
}

type Snapshot struct {
	Hash         string   `json:"hash"`
	Timestamp    int64    `json:"timestamp"`
	Topology     int64    `json:"topology"`
	Transactions []string `json:"transactions"`
	Version      int      `json:"version"`
}

type Round struct {
	End        int         `json:"end"`
	Hash       string      `json:"hash"`
	Node       string      `json:"node"`
	Number     int         `json:"number"`
	References Reference   `json:"references"`
	Snapshots  []*Snapshot `json:"snapshots"`
	Start      int         `json:"start"`
}

func (m *MixinNetwork) GetRoundByHash(x string) (*Round, error) {
	b, err := m.callRPC("getroundbyhash", []any{x})
	if err != nil || b == nil {
		return nil, err
	}
	var r Round
	err = json.Unmarshal(b, &r)
	return &r, err
}

func (m *MixinNetwork) GetRoundByNumber(id string, number int) (*Round, error) {
	b, err := m.callRPC("getroundbynumber", []any{id, number})
	if err != nil || b == nil {
		return nil, err
	}
	var r Round
	err = json.Unmarshal(b, &r)
	return &r, err
}