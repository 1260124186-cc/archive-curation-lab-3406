# 修复前故障复现（Docker）

## 项目与标准命令
项目为档案策展实验室，标准命令为 `go build ./...`、`go test ./...`，业务入口为 `go run ./cmd/archivectl workflow publish`。

## 环境构建与编译
在当前机器上，埋错环境执行 `GOCACHE="$PWD/.gocache" go build ./...` 通过；容器构建命令为 `docker build --progress=plain -f benzhi.Dockerfile .`。

## 故障触发步骤
并行运行 `go test -race -count=1 -run TestConcurrentPublishWorkflowKeepsSharedStateConsistent ./internal/app` 和 `go test -race -count=1 -run TestStoreRetainsEveryConcurrentRecord ./internal/catalog`。

## 实际错误输出
测试出现 `WARNING: DATA RACE`，并进一步以 `fatal error: concurrent map writes` 结束；对应测试返回 `FAIL`。

## 期望行为
并发执行发布流程时每条记录都应保留，并且每次操作都应留下对应的审计信息，不应出现数据竞争或并发 map 写入错误。
