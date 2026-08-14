# 会话注册表

CLI → Manager → Registry；并发注册应正确计数。

## 测试

```bash
set GOTOOLCHAIN=local
go test ./... -count=1
```
