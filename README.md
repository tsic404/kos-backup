# kos-backup

KOS 系统应用项目：扩展包 — 备份策略、恢复、演练与目标。

- 设计：`tsic/kos-design` 仓的 `kos-backup/`（范围、契约、验收、决策记录）
- 设计依据：`tsic/kos-design@05bf60a`

## 边界

- 备份策略与恢复作业由 kosd 控制器执行；本项目只提供界面与动作。
- 恢复默认到新实例；原地恢复必须显式声明并停机。
- 不把快照宣传成备份（KOSD-F-12）；不删除源数据或绕过恢复流程；不实现存储后端或复制协议。
- 本产品无自有数据面：策略、运行与恢复由内核对象承载，窗口只读投影并提交动作。因此 `App` 清单的 `backend` 缺席，应用是 UI-only（KOSD-C-73、KOSD-C-12）。

## 制品

`kos-backup` 是独立扩展包，以系统组件安装，与第三方扩展走同一条打包与安装路径（KOSD-C-17、SDK-C-4）。

| 部分 | 位置 | 职责 |
|---|---|---|
| 扩展声明 | `declaration.go` | KOSD-C-18 声明与 `App` 窗口清单（KOSD-C-73）：窗口默认/最小尺寸、`single` 实例模式、`normal` 默认状态、独立 origin 的入口、本包图标、空权限集 |
| UI 资产 | `assets/` | 随包分发的文档、图标与浏览器侧模块；包摘要覆盖清单与全部资产 |
| 打包入口 | `cmd/kos-backup-pack` | 经 kos-sdk `packaging` 校验并生成带摘要的包，打印安装请求要写的摘要 |
| 控制面客户端 | `assets/app/control.js` | 只经控制面 API 读写（KOSD-C-12）：投影带观测时间、写请求返回已接受与对象引用、一次调用一个请求、不缓存不重试不翻页 |
| 备份页模型 | `assets/app/model.js` | BACKUP-C-1 的逐项读视图：策略、运行、目标与失败域、演练与差异项，每项带来源类型与来源（KOSD-C-53）；活动运行追溯到 `status.running`，上次完成结果另标 `status.lastBackup`；存在差异时差异项标计算源、KOSD-C-42 规则与实际输入运行；恢复结果面（BACKUP-C-3）：阶段、基线、观测值与差异项，按 KOSD-C-42 的四项全等判定成功，不一致判失败并列出差异；2 分钟陈旧阈值（KOSD-C-13）；目标未配置、来源不可观察或对象不可读时给原因 |
| 动作提交 | `assets/app/actions.js` | 恢复与演练入口：恢复默认提交恢复到新实例，显式声明后提交原地恢复并把控制面的拒绝原因交回入口（BACKUP-C-3）；演练经控制面动作请求触发（KOSD-C-42） |
| 窗口渲染 | `assets/app/render.js` | BACKUP-C-1 的四项视图：策略、运行、目标与失败域、演练与差异项逐项可读，并逐项展示来源类型与来源；差异来源跟差异表一起渲染，无比较结果时不标计算源；恢复入口的运行选择、原地声明与停机要求，恢复结果的阶段、基线、观测值、差异项与源对象保留；陈旧标记；未配置目标、不可观察来源、不可读对象与演练失败给原因与差异项 |
| 窗口装配 | `assets/app/main.js`、`assets/app/window.css` | 按控制面返回的游标读完全部策略页后渲染；恢复与演练表单提交后显示已接受与对象引用，不等待终态 |

窗口文档 `assets/index.html` 是入口，加载 `assets/app/main.js`；同源控制面 API 由桌面 BFF 代理（KOSD-C-12），窗口不自建数据路径。策略、运行、目标与演练的渲染与入口界面由 `assets/app/render.js` 承载，读取与提交复用上面的模块。

## 构建与测试

```sh
make build        # 产出 dist/kos-backup-<version>.tar.gz，并打印摘要
make verify       # gofmt + go vet + 模块语法检查
make unit         # Go 单测 + 浏览器侧单测
make gate-test    # 覆盖率门自身的 lcov 校验判例
make integration  # 需要装载路径的契约证据，不计入覆盖率
make coverage     # 覆盖率门：Go 语句、Node 行，均 ≥80%
make test         # 全量本地入口：unit + integration
```

覆盖率用同一命令给出两版数值，报告写在 `dist/coverage/`：

```sh
make coverage
```

- Go 按自有生产包（根包与 `cmd/kos-backup-pack`）的语句计，逐文件列出命中/总数，覆盖 `declaration.go`、`assets.go`、`pack.go` 与打包入口。`tests/integration` 需要完整装载路径，保留为契约证据，不计入。
- Node 按 `assets/**/*.js` 的行计，逐文件列出命中/总数。测试以 `--test-coverage-include-all` 运行，未被测试加载的生产模块由工具本身给出 `0/N` 并计入分母；报告缺少、重复、空 `SF`、源记录外的计数、格式错误或多出生产清单外的记录都会让门禁失败，没有手填行数的通道。需要 Node 26.7 或更新版本；校验判例见 `hack/coverage_gate_test.sh`。
- 测试与生成代码不在生产源码清单内。

## 测试

用例按设计判据组织。TC 编号只作追溯，文件与用例名表达场景与可观察结果（`场景__预期结果`）。

| 文件 | 覆盖 |
|---|---|
| `tests/unit/page/read.test.js` | BACKUP-TC-1：备份页三种状态逐项读取，状态等于内核对象；未配置目标、对象不可读与失败域无法判定给原因；陈旧标记；恢复入口提交 |
| `tests/unit/page/sources.test.js` | BACKUP-TC-1：四项来源类型与来源、差异计算源与规则、陈旧标记、引用无对象的原因，以及渲染后的来源标签 |
| `tests/unit/page/render.test.js` | BACKUP-TC-1：渲染后的四项视图、陈旧标记、原因与入口表单默认值 |
| `tests/unit/page/pagination.test.js` | BACKUP-TC-1：按控制面游标读完全部策略页后一次渲染 |
| `tests/unit/policy/write.test.js` | BACKUP-TC-72：创建与修改策略的字段、所有者由控制面写入、命中他人应用被拒、非法字段在窗口内拒绝 |
| `tests/unit/policy/write-render.test.js` | BACKUP-TC-72：新建与修改表单的字段集合、回填、被拒原因与字段校验 |
| `tests/unit/policy/submit.test.js` | BACKUP-TC-72：提交被接受/被拒绝后页面呈现 |
| `tests/unit/policy/ownership.test.js` | BACKUP-TC-73：修改入口按会话与所有者授予，越权提交被拒且字段不变 |
| `tests/unit/policy/ownership-render.test.js` | BACKUP-TC-73：渲染后的修改入口、回填与越权拒绝 |
| `tests/unit/restore/verification.test.js` | BACKUP-TC-69：四项全等判成功、四项任一单独不一致判失败、作业报失败、缺基线/缺观测值，写请求只含恢复作业 |
| `tests/unit/restore/verification-render.test.js` | BACKUP-TC-69：基线与观测值两栏各按本栏渲染，差异行逐项带两栏数值 |
| `tests/unit/restore/new-instance.test.js` | BACKUP-TC-74：默认提交恢复到新实例的请求；结果投影呈现新应用/新卷与源对象 |
| `tests/unit/restore/new-instance-render.test.js` | BACKUP-TC-74：运行选择默认最近一次、结果面与空状态 |
| `tests/unit/restore/in-place.test.js` | BACKUP-TC-75：原地声明与停机门、运行中拒绝、停机后接受；结果投影呈现源对象 |
| `tests/unit/restore/in-place-render.test.js` | BACKUP-TC-75：停机要求、拒绝原因与原地结果面 |
| `tests/unit/restore/points.test.js` | BACKUP-TC-76：失败运行不列为恢复点，只有失败运行时入口不可用 |
| `tests/unit/restore/confirmation.test.js` | BACKUP-TC-76：恢复确认默认新实例、按默认提交的请求、显式原地阻塞 |
| `tests/unit/drill/failure.test.js` | BACKUP-TC-71：演练失败的原因与差异项、备份不标成功、演练动作提交 |
| `tests/unit/drill/failure-render.test.js` | BACKUP-TC-71：页面上的失败状态、原因与差异项 |
| `tests/unit/drill/failure-domain.test.js` | BACKUP-TC-70：同失败域预检拒绝、快照不当备份、失败域无法判定的提示 |
| `tests/unit/drill/failure-domain-render.test.js` | BACKUP-TC-70：表单层拒绝、提示与快照呈现 |
| `tests/unit/drill/from-policy.test.js` | BACKUP-TC-76：演练只使用最近成功运行、差异项与提交请求 |
| `declaration_test.go` | KOSD-AC-72：声明不含组件依赖，可独立装载 |
| `assets_test.go` | SDK-C-4：资产集合、路径顺序与磁盘字节一致 |
| `pack_test.go` | KOSD-C-17 / SDK-C-4：清单等于声明、归档条目与摘要、可验证、确定性、内核解析 |
| `cmd/kos-backup-pack/main_test.go` | KOSD-C-17：打包入口的成功、帮助（0）、坏参数（2）、写入失败（1）退出码与输出 |
| `tests/integration/install/install_test.go` | KOSD-TC-155：装载与卸载的契约证据（不计覆盖率） |

TC-74/75/76 的用例只断言窗口发出的请求和读到的结果投影；新建应用/卷、源对象与 PVC 的实际保留由控制器测试和独立运行证据承担，不以夹具代替。

旧验收目录与旧调用已按映射确认清理：清理前检索 10 处引用，清理后同范围检索 0 处；`tests/integration/install` 契约用例与产品/安装脚本保留；覆盖率只计 `tests/unit`。

浏览器侧用例以 `node --test` 运行，控制面由用例内的假实现按控制面 API 的路由回答；Go 单测直接读嵌入资产与打包结果，装载/卸载用例用内存控制面与桌面应用宿主走完整装载路径。
