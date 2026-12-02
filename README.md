# Kratos App Layout

基于 Kratos v3 的 Go 服务骨架，用于 monorepo 中的 `app/<服务名>` 子项目。
保留 HTTP/gRPC 服务入口、Wire 依赖注入、配置加载和 GORM/MySQL 连接，
业务接口、领域逻辑和仓储实现由具体服务补充。

## Monorepo 接入

在 monorepo 根目录执行以下命令生成 app，`{svc-name}` 替换为实际服务名：

```bash
kratos new app/{svc-name} --nomod --repo https://github.com/flightzw/kratos-layout.git --branch create-app