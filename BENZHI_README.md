# archive-curation-lab__004 Docker 交付说明

## 项目概览
- 档案策展实验室帮助研究馆员接收田野记录、组织主题集合、完成同行复核，并把可公开材料编入展览清单。它不依赖在线服务，适合本地演示和测试。
- Go module: `example.com/archive-curation-lab`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/archivectl
```

## Docker 构建

```bash
./build_benzhi_docker.sh archive-curation-lab__004-benzhi linux/amd64
docker run --rm -it archive-curation-lab__004-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `12`
