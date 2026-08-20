# 修复前故障复现（Docker）

## 项目与标准命令
项目为档案策展实验室，标准命令为 `go build ./...`、`go test ./...`，业务入口为 `go run ./cmd/archivectl workflow publish`。

## 环境构建与编译
当前机器为 arm64。埋错环境执行 `go build ./...` 通过；容器构建命令为 `docker build --progress=plain -f benzhi.Dockerfile .`，镜像构建通过。

## 故障触发步骤
执行 `go test -count=1 -run TestPublishContextHonorsCancellation ./internal/publish`。

## 实际错误输出
```text
--- FAIL: TestPublishContextHonorsCancellation (0.00s)
    context_publish_regression_test.go:21: expected cancellation
FAIL
FAIL	example.com/archive-curation-lab/internal/publish	0.001s
FAIL
```

## 期望行为
收到取消信号后应立即停止发布，不写入公开目录、发布记录或后续状态。
