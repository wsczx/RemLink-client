package session

import "encoding/xml"

type DTD struct {
	XMLName      xml.Name `xml:"config-auth"`
	Type         string   `xml:"type,attr"`
	SessionToken string   `xml:"session-token"`
	Auth         auth     `xml:"auth"`
	Config       config   `xml:"config"`
}

type auth struct {
	Message    string    `xml:"message"`
	Error      authError `xml:"error"`
	SsoV2Login string    `xml:"sso-v2-login"`
}

type authError struct {
	Value string `xml:",chardata"`
}

type config struct {
	Opaque  opaque          `xml:"opaque"`
	Profile ProfileManifest `xml:"vpn-profile-manifest>vpn>file"`
}

type opaque struct {
	CustomAttr customAttr `xml:"custom-attr"`
}

type customAttr struct {
	DynamicSplitExcludeDomains string `xml:"dynamic-split-exclude-domains"`
	DynamicSplitIncludeDomains string `xml:"dynamic-split-include-domains"`
}
