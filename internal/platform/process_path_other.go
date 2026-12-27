//go:build !darwin

package platform

// ProcessExecutable 在非 Darwin 平台返回空路径。
func ProcessExecutable(int) string {
	return ""
}
