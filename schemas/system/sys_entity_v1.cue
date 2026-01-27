package system

#Entity: {
	publicKey: string & =~"^[A-Za-z0-9+/=]+$"
	contributors: [...string]
	protocolHash: string
	type?:        string
}
