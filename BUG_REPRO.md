# 修复前故障复现（Docker）

## 项目与标准命令
项目为档案策展实验室，标准命令为 `go build ./...`、`go test ./...`，业务入口为 `go run ./cmd/archivectl workflow publish`。

## 环境构建与编译
当前机器为 arm64。埋错环境执行 `go build ./...` 通过；容器构建命令为 `docker build --progress=plain -f benzhi.Dockerfile .`，镜像构建通过。

## 故障触发步骤
执行 `go test -race -count=1 -run TestRecordsSnapshotIsSafeDuringWrites ./internal/catalog`。

## 实际错误输出
```text
==================
WARNING: DATA RACE
Read/write access to the shared catalog records map was detected while Records and SaveRecord ran concurrently.
--- FAIL: TestRecordsSnapshotIsSafeDuringWrites (0.00s)
    testing.go:1712: race detected during execution of test
FAIL
FAIL	example.com/archive-curation-lab/internal/catalog	0.756s
FAIL
```

## 期望行为
并行接收与读取目录时应保持同步，不能产生 data race 或不完整快照。
