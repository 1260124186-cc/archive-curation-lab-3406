# 修复前故障复现（Docker）

## 项目与标准命令
项目为档案策展实验室，标准命令为 `go build ./...`、`go test ./...`，业务入口为 `go run ./cmd/archivectl workflow publish`。

## 环境构建与编译
在当前机器上，埋错环境执行 `GOCACHE="$PWD/.gocache" go build ./...` 通过；容器构建命令为 `docker build --progress=plain -f benzhi.Dockerfile .`。

## 故障触发步骤
执行 `go test -run '^TestSubmitBatchPreservesDistinctRecords$' -count=1 ./internal/intake`，再执行 `go test -run '^TestRepeatedPublishWorkflowKeepsHistoricalRecords$' -count=1 ./internal/app`。

## 实际错误输出
第一条测试失败并报告 `stored records = 1, want 3`；第二条测试失败并报告 `records after two publishes = 1, want 2`。

## 期望行为
批量接收应保留每条档案，连续复核和公开发布应保留此前已经发布的历史内容，不应被后一次操作覆盖。
