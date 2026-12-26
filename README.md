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
