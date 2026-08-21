# task147-cableguard — Benzhi 评测说明

## 业务问题

CableGuard 是海底光缆故障隔离与供电保护协调引擎。它保存登陆站、海缆段、供电馈线、承载电路、告警和隔离计划；针对段或站点告警计算影响电路、备用路径与隔离动作，并在重启后恢复未完成计划和审计事件。

## 本地命令

```bash
go build ./...
go run . --addr=:8080 --db=cableguard.db
go test ./...
go run . --smoke-test --db=/tmp/cableguard.db
```

服务启动后访问 `http://localhost:8080/`。页面会请求 `/health` 和 `/reports/topology`，展示当前拓扑、告警与保护电路风险。

## Docker

`build_benzhi_docker.sh <镜像名> <平台>` 使用根目录 `benzhi.Dockerfile` 构建评测镜像。

```bash
bash ./build_benzhi_docker.sh cableguard:amd64 linux/amd64
docker run --rm cableguard:amd64 go version
docker run --rm cableguard:amd64 bash -c 'cd /app && go run . --smoke-test --db=/tmp/cableguard.db'

bash ./build_benzhi_docker.sh cableguard:arm64 linux/arm64
docker run --rm cableguard:arm64 go version
docker run --rm cableguard:arm64 bash -c 'cd /app && go run . --smoke-test --db=/tmp/cableguard.db'
```

进入评测镜像：`docker run -it cableguard:amd64`。

项目使用 Go 1.26.3、SQLite 3.46.1 和原生 HTML/CSS/JavaScript；页面通过 `//go:embed` 编入 Go 二进制，没有 Node 依赖或独立前端构建产物。
