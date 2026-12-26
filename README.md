# quant-desk

本地金融数据工具。`server/` 是 Go、Cobra 和 Fiber 服务，`web/` 使用 Vite、React、TanStack Router、Query 和 Tailwind CSS。目前只有基础首页和健康检查，尚未接入数据源。

## 使用 Docker Compose

在仓库根目录执行以下命令构建两个镜像并等待服务就绪。

```sh
docker compose up -d --build --wait
docker compose ps
```

| 服务 | 本机地址 | 容器端口 |
| --- | --- | --- |
| Web（Nginx） | [首页](http://127.0.0.1:3001/) | 80 |
| Go（Fiber） | [健康检查](http://127.0.0.1:3000/health) | 3000 |

Compose 只将端口发布到本机。Web 等待 Go 服务健康检查通过后再启动。使用 `docker compose logs -f` 查看日志，使用 `docker compose down` 停止并移除容器。切换到本机开发前请先释放这两个端口。

如果构建时出现 `proxyconnect ... connection refused`，且本机可直连 Go 和 npm 仓库，可以仅对本次构建清空代理参数。

```sh
docker compose build --build-arg HTTP_PROXY= --build-arg HTTPS_PROXY= \
  --build-arg http_proxy= --build-arg https_proxy= \
  --build-arg ALL_PROXY= --build-arg all_proxy=
docker compose up -d --wait
```

## 直接运行 Go

使用 Go 1.26 或更高版本。在 `server` 目录下可以独立开发和运行，无需安装 Node.js。

```sh
cd server
go run . --help
go run . serve
```

服务默认监听本机地址。另开终端执行 `curl http://127.0.0.1:3000/health`，正常时返回 `{"status":"ok"}`。在服务终端按 Ctrl+C 退出。

## 本地配置

仓库维护 [config.yml.example](server/conf/config.yml.example) 作为配置示例。新增配置项时同步更新示例，避免写入私密值。首次本地测试可在仓库根目录复制一份，Git 会忽略本地的 `config.yml`。

```sh
cp -n server/conf/config.yml.example server/conf/config.yml
```

[CLI 入口](server/main.go) 优先读取 `~/.quant-desk/config.yml`，不会自动加载 `.example` 文件。

找不到用户目录下的文件时，从进程当前目录开始，最多向上查找 4 级。每级依次检查 `config.yml`、`conf/config.yml`、`config/config.yml`。只读取首个命中的文件。读取失败、字段拼写错误或配置无效时，服务会报错退出。所有位置都没有文件时，仍可使用环境变量或命令行参数启动。

| 字段 | 默认值 | 环境变量 | 命令行参数 |
| --- | --- | --- | --- |
| `server.host` | `127.0.0.1` | `QUANT_DESK_SERVER_HOST` | `--host` |
| `server.port` | `3000` | `QUANT_DESK_SERVER_PORT` | `--port` |
| `db.dsn` | `sqlite://data/quant-desk.db` | `QUANT_DESK_SERVER_DB_DSN` | — |
| `db.log_level` | `error` | `QUANT_DESK_SERVER_DB_LOG_LEVEL` | — |

显式命令行参数优先于非空环境变量，环境变量优先于文件。修改后重新启动服务。Docker 容器默认不挂载宿主机的配置文件。

服务加载配置后通过 `server/infra/db` 初始化 `AppConfig.DB`，数据库连接失败时不会监听 HTTP 端口。默认使用 SQLite，数据库文件相对于进程工作目录生成；从 `server` 启动时为 `server/data/quant-desk.db`。该目录只提交 `.keep`，数据库文件及 SQLite 附属文件均由 Git 忽略。Docker Compose 将 `server/data` 映射到容器 `/app/data`，并通过环境变量设置绝对路径 `sqlite:///app/data/quant-desk.db`，因此持久化文件仍位于宿主机的 `server/data/quant-desk.db`。

启动时调用 `conf.Load(cmd)`，成功后内部代码通过 `conf.Get()` 只读访问全局配置。首次加载成功前，`Get()` 返回 `nil`。后续加载失败会保留上一次有效配置。

直接调用 `conf.Load(nil)` 的单元测试不会执行 `main()`，因此不会自动搜索 `~/.quant-desk`。测试仍会读取工作目录及其上级目录的配置和环境变量，可用 `t.Chdir` 和 `t.Setenv` 隔离。多次调用 `AddConfigPath` 时，最后注册的目录最先查找。

应用配置定义在 [server/conf/app_config.go](server/conf/app_config.go)。[通用加载包](server/common/config/config.go) 的 `config.Initialize("config.yml", &cfg, cmd)` 先解析主文件，再依次处理 `file`、`env` 和 `flag` 标签，最后统一校验。传入 `nil` 只跳过命令行参数覆盖，校验仍然执行。比如 `file:"settings.yml"` 从主文件所在目录优先读取子配置，再按搜索路径查找。显式引用的文件缺失会报错。标签值为 `-` 时跳过该字段及其子字段。

## 从仓库根目录运行

使用 Node.js 24、pnpm 12.23.0 和 Go 1.26，通过 Turborepo 运行两个项目。

```sh
pnpm install --frozen-lockfile
pnpm dev
```

| 命令 | 用途 |
| --- | --- |
| `pnpm dev` | 启动 Web 开发服务器和 Go 服务，访问 [首页](http://127.0.0.1:3001/) 和 [健康检查](http://127.0.0.1:3000/health) |
| `pnpm build` | 构建 `web/dist/` 和 `server/bin/quant-desk` |
| `pnpm start` | 构建后启动 Go 服务和 [Vite 本地预览](http://127.0.0.1:3001/) |
| `pnpm lint` | 运行 Biome 检查和 Go 静态检查 |
| `pnpm check-types` | 生成文件路由树并运行 TypeScript 类型检查 |
| `pnpm test` | 运行 Go 测试 |
| `pnpm vet` | 运行 Go 静态检查 |

只启动一个项目时，执行 `pnpm --filter @quant-desk/web dev` 或 `pnpm --filter @quant-desk/server dev`。

## 提交检查

安装依赖时会自动安装 Lefthook。提交前 Biome 检查并修复暂存的脚本、JSON 和 CSS 文件，将修复重新暂存。提交信息遵循 Conventional Commits，例如 `feat(web): 初始化首页`。
