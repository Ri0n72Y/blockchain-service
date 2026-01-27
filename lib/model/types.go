package model

type RawRecord struct {
	Protocol     string `json:"protocol"`
	ProtocolHash string `json:"protocolHash"`
	CreatedBy    string `json:"createdBy"` // PublicKey
	CreatedAt    string `json:"createdAt"`
	Data         any    `json:"data"`
}

type Record struct {
	ID        string `json:"id"` // Hash
	Signature string `json:"signature"`
	RawRecord
}

type Protocol struct {
	ID           string   `json:"protocolId"`
	Version      string   `json:"version"`
	Package      string   `json:"package"`
	Schema       string   `json:"schema"`
	Contributors []string `json:"contributors"`
	Description  string   `json:"description"`
}

type Entity struct {
	PublicKey    string   `json:"publicKey"`
	Type         string   `json:"type"`
	Contributors []string `json:"contributors"`
	ProtocolHash string   `json:"protocolHash"`
	Data         any      `json:"data,omitempty"`
}

type Block struct {
	Header  BlockHeader `json:"header"`
	Records []Record    `json:"records"`
}

type BlockHeader struct {
	Hash         string `json:"hash"`
	PreviousHash string `json:"previousHash"`
	CreatedAt    string `json:"createdAt"`
	Packer       string `json:"packer"`
	Signature    string `json:"signature"`
}
