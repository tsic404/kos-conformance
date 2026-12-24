# kos-conformance 操作

> 本页承接根 README 移出的报告、结论与扩展制品正文；根 README 只保留运行入口与边界。
> 设计依据在 `tsic/kos-design` 仓的 `kos-conformance/`（内部资料，需该仓访问权限；不是使用前提）。

## 报告与结论

一次运行输出一份报告：每条用例给出 `passed`、`failed` 或 `not-run` 之一，未通过项与未执行项分列。

- 单条用例失败不中止运行，其余用例照常给出结果。
- 用例因前置不满足而未运行（`acceptance.ErrPrerequisite`）记为未执行，不计入通过项。
- 没有注册实现的 Provider 全部记为未执行，绝不计为通过。
- 整体结论：运行摘要与发行版记录一致且全部用例通过才记 `passed`；一致但存在未通过或未执行记 `failed`；摘要不一致记 `incomparable`，报告同时给出运行摘要与发行版摘要。

`run` 的标志与退出码：

| 标志 | 作用 |
|---|---|
| `-provider <name>` | 被测 Provider 名；必填 |
| `-distribution-digest sha256:<hex>` | 发行版记录的用例集摘要；必填，缺省时运行无法判定可比 |
| `-json` | 输出与文本报告同内容的机器可读报告 |

结论不是 `passed` 时退出码为 1；未给出子命令或子命令未知时为 2。报告中的 `run digest` 是本次执行的用例集摘要，
`distribution digest` 是调用方给出的记录；两者一致才可比。

本仓二进制不注册任何 Provider 实现，因此裸套件运行时：

```text
provider:            example-provider
run digest:          sha256:253f698a55a249ebd3118a725d40a05382ebcd980a901620508a3424d4415409
distribution digest: sha256:253f698a55a249ebd3118a725d40a05382ebcd980a901620508a3424d4415409
verdict:             failed
```

`failed (0)`、`not run (44)`，退出码 1。发行版在自己的入口用 `acceptance.Registry` 注册实现后，
同一运行器才给出真实逐条结果。摘要不一致时 `verdict: incomparable`，`run digest` 与
`distribution digest` 同时出现，退出码 1。

## 扩展制品

本产品按独立扩展交付：声明由 `release/` 给出，包由 kos-sdk 的打包工具产出，装载与卸载走系统组件的同一通道。

- 声明面取本仓 `go.mod` 锁定的 kos-sdk `v0.0.0-20261105095206-0a281eb1d790` 的 `manifest.ExtensionManifest` 字段集合（`id`、`version`、`frameworkVersion`、`contributions`、`dependencies`、`permissions`、`config`、`status`、`uninstallRetention`），也是 `dist/kos-conformance-0.1.0.tgz` 内 `manifest.json` 的实际顶层字段。该字段集合只描述这个锁定的打包版本；SDK 升级后字段集合可能变化，以当时依赖版本的 `manifest.ExtensionManifestFields` 为准，不能把这组键当作新版 SDK 的通用字段（当前 kos-sdk 主线的同名结构已使用 `identifier`、`configuration`、`retention` 等字段）。本产品不贡献任何类别：没有页面、窗口、对象类、控制器、能力与设置项，也不声明写入范围，所以装载不产生终端用户页面或窗口，也不改变内核 kind 集合、能力基线与写者表。
- 打包：`make package`（`cmd/kos-conformance-package`）调用 kos-sdk 的 `packaging.Pack` 产出 `dist/kos-conformance-0.1.0.tgz` 与同名 `.digest` 并打印摘要。包内只有 `manifest.json`、`digest` 与清单声明的资产（本产品没有 UI 资产）；摘要覆盖清单与全部资产，`packaging.Verify` 是安装路径对包的检查，第一方与第三方同一条路径。`make package` 成功只表示产出了包；安装路径仍以 `packaging.Verify` 的结果为准。

  ```text
  artifact: dist/kos-conformance-0.1.0.tgz
  digest: sha256:4da8af932836b841a194437449cdbce2e5f5827533d1984a5dc81837f4e565f9
  ```

- 装载与卸载：以系统组件安装——把包放到分发位置，用该包的摘要创建系统组件对象（`spec.package.reference` 指向包、`spec.package.digest` 取打印的摘要）；卸载即删除该系统组件。没有本产品专用的安装入口、API 或清单字段。
