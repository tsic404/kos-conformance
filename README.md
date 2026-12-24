# kos-conformance

KOS 平台项目：契约测试套件 — 能力、Provider、扩展与应用的一致性。

kos-conformance 按发行版用例集验证能力、Provider、扩展与应用，输出逐条结果与用例集摘要。它不提供产品页面，不写能力状态：运行由运行者直接执行，结论留在报告里。

本仓只发行套件本身，不链接任何 Provider 实现。单独运行本仓二进制时，全部用例记为未执行（`not-run`），整体结论不是 `passed`，退出码非零；发行版在自己的入口注册实现后，同一运行器才给出真实结果。

- 设计（内部资料，需 `tsic/kos-design` 仓访问权限；不是使用前提）：该仓 `kos-conformance/` 的范围、契约、验收与决策记录。

## 运行入口

前置：Go 1.26 或更新（见 `go.mod`）与 `make`；在本仓检出内执行。

```sh
make build
bin/kos-conformance digest
```

预期输出（一行，同一用例集固定）：

```text
sha256:253f698a55a249ebd3118a725d40a05382ebcd980a901620508a3424d4415409
```

`bin/kos-conformance cases` 打印同一摘要，再按能力、Provider、扩展、应用四组列出全部用例：
能力 19 条、Provider 7 条、扩展 10 条、应用 8 条，共 44 条；每行给出用例集、用例、契约条目与判据版本。
完整矩阵与逐行预期见[用例集参考](docs/reference.md#用例集)。

`run` 需要构建后的二进制、一个 Provider 名和发行版记录的用例集摘要。下面的命令直接使用本 checkout 的用例集摘要演示裸套件，可原样执行：

```sh
make build
bin/kos-conformance run -provider example-provider \
  -distribution-digest sha256:253f698a55a249ebd3118a725d40a05382ebcd980a901620508a3424d4415409
```

- `-provider`：被测 Provider 名；二进制内必须已注册该 Provider 的实现（`acceptance.Registry`）。
- `-distribution-digest`：发行版记录的用例集摘要；没有记录的运行无法判定可比。

本 checkout 的摘要只用于演示；正式验证必须取独立记录的发行摘要，并在二进制内注册被测 Provider 的实现。

本仓二进制未注册任何实现，因此上面的命令运行后，报告首部与计数为：

```text
provider:            example-provider
run digest:          sha256:253f698a55a249ebd3118a725d40a05382ebcd980a901620508a3424d4415409
distribution digest: sha256:253f698a55a249ebd3118a725d40a05382ebcd980a901620508a3424d4415409
verdict:             failed
```

每条用例为 `not-run`（首条示例）：

```text
  not-run  kos/conformance/storage-volume-v1 volume.provision  KOSD-C-09@v1  observed: no implementation is registered for provider example-provider
```

报告末尾为 `failed (0)`、`not run (44)`，退出码 1。这不是通过，也不表示 Provider 不合格；
发行版注册实现后才产生真实逐条结果。摘要不一致时 `verdict: incomparable`，报告同时给出运行摘要与
发行版摘要，退出码同样非零。`-json` 输出同内容的机器可读报告。

## 文档导航

| 主题 | 权威位置 |
|---|---|
| <a id="模块"></a>模块 | [模块职责](docs/reference.md#模块) |
| <a id="用例集"></a>用例集 | [四组用例矩阵](docs/reference.md#用例集) |
| <a id="用例集摘要"></a>用例集摘要 | [摘要覆盖与可比性](docs/reference.md#用例集摘要) |
| <a id="报告与结论"></a>报告与结论 | [逐条结果、失败与未执行](docs/operations.md#报告与结论) |
| <a id="扩展制品"></a>扩展制品 | [声明、打包、装载与卸载](docs/operations.md#扩展制品) |
| 开发与测试 | [自测与用例命名](docs/development.md#自测) |

## 边界

- 不提供产品页面，不写能力状态；运行由运行者直接执行。
- 未运行（`not-run`）的用例不计入通过，没有注册实现的 Provider 全部记为未执行。
- 整体结论只在运行摘要与发行版记录一致且全部用例通过时为 `passed`；存在未通过或未执行项时为 `failed`，
  摘要不一致时为 `incomparable`。
- 不把自报结果当作验证，不替代项目验收或实现仓的验收用例。

## 自测

```sh
make lint        # gofmt 检查与 go vet
make test        # go test ./...
make coverage    # Go 语句覆盖率，低于 80% 失败
make package     # 产出扩展包与 .digest 并打印摘要
```

合入 `main` 或推送 `v*` 标签后，CI 的 `publish` 作业把同一包与 `.digest` 发布到 `ghcr.io/tsic404/kos-conformance`（标签 `main`、`sha-<提交短码>` 或标签名），可用 `oras pull ghcr.io/tsic404/kos-conformance:<tag>` 取回。

用例命名与开发细节见[开发与测试](docs/development.md#自测)。
