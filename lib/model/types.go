package model

type RawRecord struct {
	Protocol     string `json:"protocol" bson:"protocol"`
	ProtocolHash string `json:"protocolHash" bson:"protocolHash"`
	CreatedBy    string `json:"createdBy" bson:"createdBy"` // PublicKey
	CreatedAt    string `json:"createdAt" bson:"createdAt"`
	Data         any    `json:"data" bson:"data"`
}

type Record struct {
	ID        string `json:"id" bson:"_id,omitempty"` // Hash
	Signature string `json:"signature" bson:"signature,omitempty"`
	RawRecord
}

type Protocol struct {
	ID           string   `json:"protocolId" bson:"protocolId"`
	Version      string   `json:"version" bson:"version"`
	Package      string   `json:"package" bson:"package"`
	Schema       string   `json:"schema" bson:"schema"`
	Contributors []string `json:"contributors" bson:"contributors"`
	Description  string   `json:"description" bson:"description"`
}

type Entity struct {
	PublicKey    string   `json:"publicKey" bson:"publicKey"`
	Type         string   `json:"type" bson:"type"`
	Contributors []string `json:"contributors" bson:"contributors"`
	ProtocolHash string   `json:"protocolHash" bson:"protocolHash"`
	Data         any      `json:"data,omitempty" bson:"data,omitempty"`
}

type Block struct {
	Header  BlockHeader `json:"header" bson:"header"`
	Records []Record    `json:"records" bson:"records"`
}

type BlockHeader struct {
	Hash         string `json:"hash" bson:"hash"`
	PreviousHash string `json:"previousHash" bson:"previousHash"`
	CreatedAt    string `json:"createdAt" bson:"createdAt"`
	Packer       string `json:"packer" bson:"packer"`
	Signature    string `json:"signature" bson:"signature"`
}
