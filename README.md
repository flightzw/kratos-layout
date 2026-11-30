# Kratos App Layout

基于 Kratos v3 的 Go 服务骨架，用于 monorepo 中的 `app/<服务名>` 子项目。
保留 HTTP/gRPC 服务入口、Wire 依赖注入、配置加载和 GORM/MySQL 连接，
业务接口、领域逻辑和仓储实现由具体服务补充。

## Monorepo 接入

在 monorepo 根目录执行以下命令生成 app，`{svc-name}` 替换为实际服务名：

```bash
kratos new app/{svc-name} --nomod --repo https://github.com/flightzw/kratos-layout.git
```

`--nomod` 使 app 复用 monorepo 根目录的 Go 模块，依赖由根目录的 `go.mod` 统一管理。

本项目的 [Makefile](Makefile) 通过 `include ../../app_makefile` 复用根目录的构建规则，
目录应按以下方式组织：

```text
<monorepo>/
├── app_makefile          # 各 app 共用的 Make 规则
├── go.mod               # 统一管理模块路径和依赖
└── app/
    └── <服务名>/          # 本项目所在目录
        ├── Makefile
        ├── cmd/server/
        ├── configs/
        └── internal/
```

接入时需要完成：

1. 使用上述命令生成 app，核对导入路径是否与根模块路径及 `app/<服务名>` 子目录一致。
2. 在根目录提供 `app_makefile`；具体 Make 目标、工具安装和构建参数以该文件为准。
3. 按 monorepo 约定接入 API、公共错误码、共享组件和代码生成配置，并在根模块中维护依赖。
4. 重新生成 Wire 注入代码，再执行构建验证。

当前工作区尚未提供根目录的 `app_makefile`，因此不能直接使用 Make 命令。
`cmd/server/wire_gen.go` 仍引用已移除的 Todo 实现，首次构建前需调整依赖声明并重新生成。
当前空的 biz、service ProviderSet 以及未被消费的 data ProviderSet 会导致 Wire 报错，
需按实际业务依赖接入或从注入声明中移除未使用的集合；生成文件应由工具更新。

## 项目结构与分层

```text
cmd/server/              程序入口、Wire 声明和生成的注入代码
configs/config.yaml      监听地址和存储配置
internal/
  conf/                  配置 proto 和生成代码
  server/                HTTP/gRPC 组装、中间件和路由注册
  service/               请求解析、DTO 与业务模型转换
  biz/                   用例、业务模型和仓储接口
  data/                  仓储实现和共享数据库连接
docs/                    保留的 OpenAPI JSON 与嵌入声明
manifest/
  buf/                   配置 proto 的生成模板
  docker/Dockerfile      容器构建文件
.air.toml                本地热重载配置
```

调用链为 `HTTP/gRPC → service → biz → data → MySQL`。
`biz` 声明仓储接口，`data` 实现接口；各层通过 `ProviderSet` 暴露依赖，
由 `cmd/server/wire.go` 组装。新增业务模型应独立于传输 DTO 和持久化模型。

当前骨架未注册业务 RPC、HTTP 路由、请求校验中间件或 API 文档路由。
保留的 OpenAPI 文件需要随实际服务接口重新生成并注册后使用。

## 本地开发

以下命令均在 `app/<服务名>` 目录执行。Go 版本以 monorepo 根目录的 `go.mod` 为准。
代码生成需要安装 Wire、Buf 及对应插件，工具版本优先遵循 monorepo 的统一配置。

先重新生成依赖注入代码：

```bash
wire ./cmd/...
```

按 [configs/config.yaml](configs/config.yaml) 准备可连接的 MySQL 数据库，
通过环境变量注入连接信息：

```bash
export KRATOS_DATABASE_SOURCE='app:password@tcp(127.0.0.1:3306)/app_db?charset=utf8mb4&parseTime=True&loc=Local'
go run ./cmd/... -conf ./configs
```

程序从工作目录加载可选的 `.env`，并读取 `KRATOS` 前缀的环境变量。
真实凭据通过本地环境或部署配置提供；如使用 `.env`，需在 monorepo 的忽略规则中排除。

默认 HTTP 监听 `0.0.0.0:8000`，gRPC 监听 `0.0.0.0:9000`。
多个 app 同时运行时，为各服务配置不同端口。安装 Air 后可执行 `air` 启用热重载；
启动命令和 Air 配置默认 `cmd` 下只有一个程序入口。

当前 `Data` 创建 MySQL 连接，并提供 `DB(ctx)` 与 `Transaction(ctx, fn)`，
仓储应使用传入的上下文访问数据库，以复用事务。
运行时不执行表结构迁移，配置中的 `auto_migrate` 尚未接入；Redis 客户端也尚未创建。
表结构与迁移由具体服务另行维护。

## 开发与验证

新增功能时，定义或接入接口生成代码，在 `biz` 中声明用例及仓储契约，
在 `data` 中实现存储访问，在 `service` 中完成请求和响应转换。
将构造函数加入对应层的 `ProviderSet`，并在 HTTP/gRPC 服务中注册接口。

修改配置 proto 后，使用现有模板生成配置代码：

```bash
buf generate --template manifest/buf/buf.gen.config.yaml
```

Buf 模块与依赖配置需由 monorepo 接入流程提供。业务 API、公共错误码和数据库模型的
生成入口由 monorepo 统一约定，本子项目当前未保留这些生成配置。
修改 Wire 输入后执行 `wire ./cmd/...`，再验证：

```bash
go test ./...
go vet ./...
go build ./cmd/...
```

静态检查和 CI 使用 monorepo 根目录的统一规则；构建、镜像和其他 Make 命令
以 `app_makefile` 实际提供的目标为准。

保留的 Dockerfile 按独立 Go 模块构建，默认从构建上下文复制 `go.mod` 和 `go.sum`，
运行时通过 `-conf /data/conf` 加载挂载配置。使用 `--nomod` 接入后，
需按 monorepo 结构调整 Dockerfile：以根目录为构建上下文，复制根模块文件和所需源码，
并将构建入口指向 `./app/<服务名>/cmd/...`。
