//go:build !android

package app

func initPlatformSSO(s *ClientService) {}

func openSystemSSO(u string) {}
