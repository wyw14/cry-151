基于 Go 实现的 ThrustCell 项目，一款用于航空发动机地面试车、测量采集与紧急停车联控的服务。

ThrustCell 以 HTTP 服务协调试车台设备、发动机接口、油门执行、高频遥测、数据采集、安全限制、紧急停车和冷却阶段。运行数据通过本地事件日志、原子快照和分段采集文件持久化。

使用固定 Go 工具链安装依赖后，可从项目根目录启动：

```text
go run ./cmd/thrustcell -addr 127.0.0.1:21251 -data ./var/thrustcell -web ./web
```

浏览器入口为 `http://127.0.0.1:21251/`，健康探测为 `GET /healthz`。四个运营页面分别提供运行、设备、联锁和事件视图。

离线构建使用已提交的 vendor：

```text
go build -mod=vendor ./...
```
