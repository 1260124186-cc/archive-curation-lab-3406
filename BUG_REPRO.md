# 修复前故障复现（Docker）

## 项目与标准命令
项目为档案策展实验室，标准命令为 `go build ./...`、`go test ./...`，业务入口为 `go run ./cmd/archivectl workflow publish`。

## 环境构建与编译
在当前机器上，埋错环境执行 `GOCACHE="$PWD/.gocache" go build ./...` 通过；容器构建命令为 `docker build --progress=plain -f benzhi.Dockerfile .`。

## 故障触发步骤
执行 `GOCACHE="$PWD/.gocache" go test -count=1 -run TestPublishWorkflowMetadata ./internal/app`，再执行 `GOCACHE="$PWD/.gocache" go test -count=1 -run TestPublishServicePreservesPublicationTime ./internal/publish`。

## 实际错误输出
两个定向测试均失败，表现为发布完成后条目和公开结果中的发布时间为空，发布时间相关结果无法匹配本次发布。

## 期望行为
一次发布产生的实际时间应同时保留在条目、公开结果和审计记录中，接收、复核以及无可发布记录时的阻止行为保持不变。
