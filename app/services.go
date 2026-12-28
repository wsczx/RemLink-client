package app

import (
	"remlink-client/base"

	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// App 装配的业务依赖集合，注入给 ClientService
type Services struct {
	Config   *base.ConfigManager
	Portal   *PortalManager
	Notifier *notifications.NotificationService
}
