# kos-conformance 开发与测试

> 本页承接根 README 移出的自测与用例命名约定；根 README 只保留入口命令。

## 自测

```sh
make lint        # gofmt 检查与 go vet
make test        # go test ./...
make coverage    # Go 语句覆盖率，低于 80% 失败
make package     # 产出扩展包并打印摘要
```

`make coverage` 用 `-coverpkg=./...` 统计全部包的语句，按 `coverage.out` 的原始计数与总语句数比较，
不比较打印的一位小数；`make test` 先运行，失败即停止。

全部用例以 `<场景>__<可观察结果>` 命名，设计编号只在注释与映射中追溯。
