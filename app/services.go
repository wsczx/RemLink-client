package app

import (
	"fmt"

	"remlink-client/base"

	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// App 装配的业务依赖集合，注入给 ClientService
type Services struct {
	Config   *base.ConfigManager
	Portal   *PortalManager
	Notifier *notifications.NotificationService
}

// 逐字段断言关键依赖已注入，缺失即返回明确错误
func (s *Services) validate() error {
	if s.Config == nil {
		return fmt.Errorf("依赖未注入: Config")
	}
	if s.Portal == nil {
		return fmt.Errorf("依赖未注入: Portal")
	}
	return nil
}
