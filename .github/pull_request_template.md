## 变更说明

请简洁说明本次 PR 的目的与主要改动。

## 关联 Issue

- Fixes #（如适用）

## 本地验证

- [ ] `go vet ./...` 通过
- [ ] `go test ./...` 通过
- [ ] `go test -tags trayintegration ./internal/app -run '^$'` 编译通过
- [ ] `go build .` 构建成功
- [ ] 涉及 UI 改动时已附上截图（日间 / 夜间）

## 补充说明

如涉及清理、卸载、白名单或管理员提权逻辑，请说明保护边界与验证方式。
