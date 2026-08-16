# Bug 复现说明

## Bug 是什么

账本服务的记账计数在进入互斥区之前被并发更新，且计数本身没有同步保护，并发调用会触发数据竞争并丢失计数。

## 如何触发

1. 使用多个 goroutine 并发新增账目。
2. 运行 `go test -race ./...`。

## 错误信息

`WARNING: DATA RACE`，并出现 `expected 20 recorded adds, got 17` 这类计数不一致。
