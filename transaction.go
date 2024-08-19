package kernel

import (
	"encoding/json"
)

type Deposit struct {
	Chain       string `json:"chain"`
	AssetKey    string `json:"asset_key"`
	Transaction string `json:"transaction"`
	Index       uint64 `json:"index"`
	Amount      string `json:"amount"`
}

type MintInput struct {
	Group  string `json:"group"`
	Batch  uint64 `json:"batch"`
	Amount string `json:"amount"`
}

type Input struct {
	Hash    string     `json:"hash"`
	Index   int        `json:"index"`
	Genesis string     `json:"genesis,omitempty"`
	Deposit *Deposit   `json:"deposit,omitempty"`
	Mint    *MintInput `json:"mint,omitempty"`
}

type Withdrawal struct {
	Address string `json:"address"`
	Tag     string `json:"tag"`
}

type Output struct {
	Type       uint8       `json:"type"`
	Amount     string      `json:"amount"`
	Keys       []string    `json:"keys,omitempty"`
	Mask       string      `json:"mask,omitempty"`
	Script     string      `json:"script,omitempty"`
	Withdrawal *Withdrawal `json:"withdrawal,omitempty"`
}

type Transaction struct {
	Version    uint8     `json:"version"`
	Asset      string    `json:"asset"`
	Inputs     []*Input  `json:"inputs"`
	Outputs    []*Output `json:"outputs"`
	Extra      string    `json:"extra"`
	Hash       string    `json:"hash"`
	Raw        string    `json:"hex"`
	Snapshot   string    `json:"snapshot"`
	References []string  `json:"references"`
}

func (m *MixinNetwork) SendRawTransaction(raw string) (*Transaction, error) {
	body, err := m.callRPC("sendrawtransaction", []any{raw})
	if err != nil {
		return nil, err
	}
	var tx Transaction
	err = json.Unmarshal(body, &tx)
	return &tx, err
}

func (m *MixinNetwork) GetTransaction(hash string) (*Transaction, error) {
	b, err := m.callRPC("gettransaction", []any{hash})
	if err != nil || b == nil {
		return nil, err
	}
	var tx Transaction
	err = json.Unmarshal(b, &tx)
	if err != nil || tx.Hash == "" {
		return nil, err
	}
	return &tx, err
}
