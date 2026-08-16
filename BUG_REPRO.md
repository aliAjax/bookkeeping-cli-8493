# Bug 复现说明

## Bug 是什么

分类统计使用的分类索引被初始化为 nil map，添加首个分类时直接写入 nil map。

## 如何触发

1. 新增任意一条有效账目。
2. 调用分类统计。

## 错误信息

`panic: assignment to entry in nil map`。
