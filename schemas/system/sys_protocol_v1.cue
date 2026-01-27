package system

#Protocol: {
	protocolId: string & =~#"^([a-zA-Z0-9\._\-@/\\?]+)$"#
	version:    string & =~"^[0-9]+\\.[0-9]+\\.[0-9]+$"
	contributors: [...string] & [_, ...]
	package:      string
	schema:       string
	description?: string
}
