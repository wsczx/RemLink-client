//go:build android

package platform

func DeviceInfo() (string, string) {
	if model := DeviceModel(); model != "" {
		return model, OsVersion()
	}
	return "Android", OsVersion()
}
