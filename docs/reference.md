# kos-conformance 参考

> 本页承接根 README 移出的模块、用例集矩阵与摘要正文；根 README 只保留运行入口与边界。
> 设计依据在 `tsic/kos-design` 仓的 `kos-conformance/`（内部资料，需该仓访问权限；不是使用前提）。

## 模块

| 组 | 模块 | 职责 | 拥有的状态 |
|---|---|---|---|
| 能力 | `capability/` | 能力用例集：基线的卷、快照、HTTP 入口，以及能力作用域、信任与需求规则 | 无 |
| Provider | `provider/` | 注册、状态与退场用例 | 无 |
| 扩展 | `extension/` | 包、声明、对象类与控制器用例 | 无 |
| 应用 | `app/` | 清单与会话用例 | 无 |
| 验收 | `acceptance/` | 运行器与结果摘要 | 无 |

用例集模型的公共类型（组、用例、用例集、摘要）在模块根的 `conformance` 包；运行入口在 `cmd/kos-conformance`。

## 用例集

发行版用例集按四组组织。每条用例带所属组、它验证的契约条目与判据版本；没有契约归属的用例在构造时就被拒绝，因此报告里不存在未归属的行。

| 组 | 用例集 | 覆盖契约 |
|---|---|---|
| 能力 | `kos/conformance/storage-volume-v1` | KOSD-C-09 |
| 能力 | `kos/conformance/storage-snapshot-v1` | KOSD-C-09 |
| 能力 | `kos/conformance/network-http-endpoint-v1` | KOSD-C-09 |
| 能力 | `kos/conformance/capability-scope-v1` | KOSD-C-09 |
| 能力 | `kos/conformance/capability-trust-v1` | KOSD-C-10 |
| 能力 | `kos/conformance/capability-demand-v1` | KOSD-C-11 |
| Provider | `kos/conformance/provider-registration-v1` | KOSD-C-47 |
| Provider | `kos/conformance/provider-deprovision-v1` | KOSD-C-48 |
| 扩展 | `kos/conformance/extension-package-v1` | KOSD-C-17 |
| 扩展 | `kos/conformance/extension-declaration-v1` | KOSD-C-18 |
| 扩展 | `kos/conformance/extension-object-class-v1` | KOSD-C-19 |
| 扩展 | `kos/conformance/extension-controller-v1` | KOSD-C-20 |
| 应用 | `kos/conformance/app-manifest-v1` | KOSD-C-73 |
| 应用 | `kos/conformance/app-session-v1` | KOSD-C-75 |

能力组的卷、快照与 HTTP 入口三组用例集接手自 kosd 的发行版用例集，用例标识沿用。

### cases 的完整输出

`bin/kos-conformance cases` 对当前发行版用例集的逐行结果（44 条）：

```text
digest: sha256:253f698a55a249ebd3118a725d40a05382ebcd980a901620508a3424d4415409

capability
  kos/conformance/storage-volume-v1          volume.provision                     KOSD-C-09@v1
  kos/conformance/storage-volume-v1          volume.bind                          KOSD-C-09@v1
  kos/conformance/storage-volume-v1          volume.expand                        KOSD-C-09@v1
  kos/conformance/storage-volume-v1          volume.delete                        KOSD-C-09@v1
  kos/conformance/storage-snapshot-v1        snapshot.create                      KOSD-C-09@v1
  kos/conformance/storage-snapshot-v1        snapshot.restore                     KOSD-C-09@v1
  kos/conformance/network-http-endpoint-v1   endpoint.host                        KOSD-C-09@v1
  kos/conformance/network-http-endpoint-v1   endpoint.path                        KOSD-C-09@v1
  kos/conformance/network-http-endpoint-v1   endpoint.tls                         KOSD-C-09@v1
  kos/conformance/capability-scope-v1        scope.baseline                       KOSD-C-09@v1
  kos/conformance/capability-scope-v1        scope.reject                         KOSD-C-09@v1
  kos/conformance/capability-scope-v1        scope.extension-required             KOSD-C-09@v1
  kos/conformance/capability-trust-v1        trust.self-report                    KOSD-C-10@v1
  kos/conformance/capability-trust-v1        trust.partial                        KOSD-C-10@v1
  kos/conformance/capability-trust-v1        trust.digest                         KOSD-C-10@v1
  kos/conformance/capability-demand-v1       demand.missing                       KOSD-C-11@v1
  kos/conformance/capability-demand-v1       demand.guarantee                     KOSD-C-11@v1
  kos/conformance/capability-demand-v1       demand.optional                      KOSD-C-11@v1
  kos/conformance/capability-demand-v1       demand.scope                         KOSD-C-11@v1

provider
  kos/conformance/provider-registration-v1   provider.registered                  KOSD-C-47@v1
  kos/conformance/provider-registration-v1   provider.empty-storage-class         KOSD-C-47@v1
  kos/conformance/provider-registration-v1   provider.result-separation           KOSD-C-47@v1
  kos/conformance/provider-registration-v1   provider.deprovision-keeps-ready     KOSD-C-47@v1
  kos/conformance/provider-deprovision-v1    provider.deprovision-blocked         KOSD-C-48@v1
  kos/conformance/provider-deprovision-v1    provider.dependents-listed           KOSD-C-48@v1
  kos/conformance/provider-deprovision-v1    provider.withdraw-blocked            KOSD-C-48@v1

extension
  kos/conformance/extension-package-v1       package.digest                       KOSD-C-17@v1
  kos/conformance/extension-package-v1       package.contributions                KOSD-C-17@v1
  kos/conformance/extension-package-v1       package.single-version               KOSD-C-17@v1
  kos/conformance/extension-package-v1       package.system-app                   KOSD-C-17@v1
  kos/conformance/extension-declaration-v1   declaration.required                 KOSD-C-18@v1
  kos/conformance/extension-declaration-v1   declaration.undeclared-invisible     KOSD-C-18@v1
  kos/conformance/extension-object-class-v1  objectclass.served-when-installed    KOSD-C-19@v1
  kos/conformance/extension-object-class-v1  objectclass.reference-blocks-delete  KOSD-C-19@v1
  kos/conformance/extension-controller-v1    controller.write-scope               KOSD-C-20@v1
  kos/conformance/extension-controller-v1    controller.unknown-isolation         KOSD-C-20@v1

app
  kos/conformance/app-manifest-v1            manifest.required-fields             KOSD-C-73@v1
  kos/conformance/app-manifest-v1            manifest.origin                      KOSD-C-73@v1
  kos/conformance/app-manifest-v1            manifest.asset-digest                KOSD-C-73@v1
  kos/conformance/app-session-v1             session.token-binding                KOSD-C-75@v1
  kos/conformance/app-session-v1             session.origin-check                 KOSD-C-75@v1
  kos/conformance/app-session-v1             session.token-expiry                 KOSD-C-75@v1
  kos/conformance/app-session-v1             session.permission-revoke            KOSD-C-75@v1
  kos/conformance/app-session-v1             session.top-navigation               KOSD-C-75@v1
```

## 用例集摘要

摘要覆盖用例集合与每条用例的判据版本，形如 `sha256:<hex>`，随报告输出，在构造用例集时算出。

- 同一用例集重复运行给出相同摘要。
- 集合变化（增删用例或用例集）或任一判据版本变化，摘要都不同。
- 描述文字不计入摘要：措辞不是判据；判据变化改判据版本。
- 用例集按标识编码，声明顺序不影响摘要；用例按执行顺序编码。

发行版把 `kos-conformance digest` 的输出作为记录，运行报告把它与实际执行的摘要并列。
