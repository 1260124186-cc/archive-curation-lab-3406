# 档案策展实验室

档案策展实验室帮助研究馆员接收田野记录、组织主题集合、完成同行复核，并把可公开材料编入展览清单。它不依赖在线服务，适合本地演示和测试。

## 用户角色

- 采集馆员提交记录和附件摘要。
- 策展编辑把记录组织为集合并安排复核。
- 审阅者给出接受、退回或补充说明的意见。

## 主要流程

1. 接收记录，校验标题、来源和摘要后生成待复核条目。
2. 组建主题集合，将通过复核的记录加入展览候选清单。
3. 完成复核，发布包含条目和标签的公开清单。

## 运行

```bash
go run ./cmd/archivectl intake --title "河谷田野笔记" --source "研究站 A" --summary "记录地貌与口述资料"
go run ./cmd/archivectl workflow intake
go run ./cmd/archivectl workflow review
go run ./cmd/archivectl workflow publish
go build ./...
go test ./...
```

## 目录

- `cmd/archivectl`：命令入口。
- `internal/intake`：记录接收与规范化。
- `internal/catalog`：集合、条目和内存目录。
- `internal/review`：复核队列与决议。
- `internal/publish`：公开清单编排。
- `internal/search`：标签和全文查询。
