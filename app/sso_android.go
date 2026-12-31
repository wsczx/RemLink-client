//go:build android

package app

import "remlink-client/platform"

func initPlatformSSO(s *ClientService) {
	platform.SetSSOHandler(s.handleSsoToken)
}

func openSystemSSO(u string) {
	platform.OpenSSO(u)
}
