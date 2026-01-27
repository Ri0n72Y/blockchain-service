package info

#MemberProfile: {
	version: "0.1.0"
	owner:   string // Member.publicKey
	name:    string & len(name) > 0
	avatar?: string & len(avatar) <= 1048576
	email?:  string & =~#"[^@ \t\r\n]+@[^@ \t\r\n]+\.[^@ \t\r\n]+"#
	mobile?: string
	contributors?: [...string]
}
