package system

#Record: {
	id:           string // hash
	protocol:     string & =~#"^([a-zA-Z0-9\._\-@/\\?]+):[0-9]+\.[0-9]+\.[0-9]+$"#
	protocolHash: string
	createdBy:    string // Member PublicKey
	createdAt:    string // ISO8601/RFC3339 字符串
	signature:    string
	data:         _
}
