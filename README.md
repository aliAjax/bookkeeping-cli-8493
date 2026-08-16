# bookkeeping-cli

一个从零实现的 Go 命令行记账工具，用于记录每天的收入和支出。数据保存在本地 JSON 文件中，路径可通过参数或环境变量配置。

## 金额约定

金额采用整数“分”存储，避免浮点误差。命令行中：

- 正数表示收入，例如 `120.50`
- 负数表示支出，例如 `-38.00`
- 零值、超过两位小数、非数字格式都会被拒绝

## 目录结构

```text
.
├── cmd
│   └── bookkeeping
│       └── main.go          # 程序入口
├── internal
│   ├── cli                  # 根命令组装
│   ├── command              # 各子命令处理
│   ├── config               # 路径配置
│   ├── model                # 领域模型
│   ├── service              # 业务服务
│   ├── store                # JSON 存储
│   └── validator            # 业务校验
├── pkg
│   └── money                # 可复用金额处理
├── data
│   └── ledger.json          # 默认数据文件
├── Dockerfile
├── go.mod
└── README.md
```

## 构建

本机无需安装 Go，可直接使用 Docker：

```bash
docker build -t bookkeeping-cli .
```

构建阶段会先运行 `go test ./...`，测试通过后再编译 Linux 可执行文件。

如果本机已经安装 Go，也可以：

```bash
go test ./...
go build -o bin/bookkeeping ./cmd/bookkeeping
```

## 运行

默认数据文件为 `data/ledger.json`。使用 Docker 运行时建议挂载一个持久化数据目录：

```bash
mkdir -p /tmp/bookkeeping-data
docker run --rm \
  -v "$PWD/data:/data" \
  -e BOOKKEEPING_DATA=/data/ledger.json \
  bookkeeping-cli --help
```

直接使用编译出的二进制：

```bash
./bin/bookkeeping --help
./bin/bookkeeping --data ./data/ledger.json add \
  --amount 120.50 --category 工资 --date 2026-08-16 --note "八月工资"
```

数据路径优先级：`--data` 参数 > `BOOKKEEPING_DATA` 环境变量 > `data/ledger.json`。

## 命令帮助

### 新增账目

```bash
bookkeeping add --amount <金额> --category <分类> --date <YYYY-MM-DD> --note <备注>
```

示例：

```bash
bookkeeping add --amount 120.50 --category 工资 --date 2026-08-16 --note "八月工资"
bookkeeping add --amount -38.00 --category 餐饮 --date 2026-08-16 --note "午饭"
```

### 查看账目

```bash
bookkeeping list
bookkeeping list --month 2026-08
bookkeeping list --category 餐饮
```

### 本月收支汇总

```bash
bookkeeping summary
bookkeeping summary --month 2026-08
```

### 按分类统计

```bash
bookkeeping category
bookkeeping category --month 2026-08
```

`category` 不指定月份时统计全部账目。

### 删除错账

先通过 `list` 查看要删除账目的 `ID`：

```bash
bookkeeping delete --id <账目ID>
```

## 数据文件

数据文件格式如下：

```json
{
  "version": 1,
  "entries": [
    {
      "id": "e-20260816150405-abcd1234",
      "amount": "120.50",
      "category": "工资",
      "date": "2026-08-16",
      "note": "八月工资",
      "created_at": "2026-08-16T15:04:05+08:00"
    }
  ]
}
```

写入采用同目录临时文件加原子替换，避免进程中断破坏已有数据。

## 校验规则

- 金额必须是非零数字，最多两位小数，绝对值不能超过 `999999999999.99`
- 分类去除首尾空白后不能为空，不能超过 32 个字符，不能包含控制字符
- 日期必须是严格 `YYYY-MM-DD` 格式的有效日期
- 备注不能超过 500 个字符
- 月份筛选必须使用严格 `YYYY-MM` 格式
