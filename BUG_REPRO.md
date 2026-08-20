# 修复前故障复现（Docker）

## 项目与标准命令
项目为档案策展实验室，标准命令为 `go build ./...`、`go test ./...`，业务入口为 `go run ./cmd/archivectl workflow publish`。

## 环境构建与编译
当前机器为 arm64。埋错环境执行 `go build ./...` 通过；容器构建命令为 `docker build --progress=plain -f benzhi.Dockerfile .`，镜像构建通过。

## 故障触发步骤
执行 `go test -count=1 -run TestSnapshotCollectionIDsAreIndependent ./internal/catalog`。

## 实际错误输出
```text
--- FAIL: TestSnapshotCollectionIDsAreIndependent (0.00s)
    snapshot_alias_test.go:15: live collection mutated: []string{"rec-other"}
FAIL
FAIL	example.com/archive-curation-lab/internal/catalog	0.001s
FAIL
```

## 期望行为
修改导出快照不得改变在线集合；后续恢复和发布应继续使用原始集合条目。
