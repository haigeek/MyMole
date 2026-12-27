//go:build !darwin

package platform

// MountedLocalVolumes 在非 Darwin 平台不返回本地卷。
func MountedLocalVolumes() (map[string]string, error) {
	return MountedVolumes(true)
}

// MountedVolumes 在非 Darwin 平台不返回卷。
func MountedVolumes(localOnly bool) (map[string]string, error) {
	return nil, nil
}
