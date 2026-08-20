# 修复前故障复现（Docker）

## 项目与标准命令
项目为档案策展实验室，标准命令为 `go build ./...`、`go test ./...`，业务入口为 `go run ./cmd/archivectl workflow publish`。

## 环境构建与编译
在当前机器上，埋错环境执行 `GOCACHE="$PWD/.gocache" go build ./...` 通过；容器构建命令为 `docker build --progress=plain -f benzhi.Dockerfile .`。

## 故障触发步骤
执行 `go test -count=1 -run TestPublishWorkflowPublishesAcceptedRecord ./internal/app`，再执行 `go test -count=1 -run TestPublishWorkflowMarksRecordPublished ./internal/app`，并运行 `go run ./cmd/archivectl workflow publish`。

## 实际错误输出
前两个定向测试均失败，发布工作流没有生成预期的公开清单；命令行发布流程无法完成正常发布。

## 期望行为
已通过复核的季节性路径记录应能生成发布清单并进入已发布状态，接收和复核工作流的现有行为保持不变。
