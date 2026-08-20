# 修复前故障复现（Docker）

## 项目与标准命令
项目为档案策展实验室，标准命令为 `go build ./...`、`go test ./...`，业务入口为 `go run ./cmd/archivectl workflow review`。

## 环境构建与编译
在当前机器上，埋错环境执行 `GOCACHE="$PWD/.gocache" go build ./...` 通过；容器构建命令为 `docker build --progress=plain -f benzhi.Dockerfile .`。

## 故障触发步骤
在同一个服务实例中连续处理两次复核工作流，执行 `go test -count=1 -run TestReviewWorkflowDoesNotReuseRecordIdentity ./internal/app`。

## 实际错误输出
测试失败并输出 `record identity reused: rec-b49cc6efec63`。

## 期望行为
两次独立的复核工作流应产生不同的记录标识，目录应同时保留两条记录，后一次处理不应改变前一次的复核任务。
