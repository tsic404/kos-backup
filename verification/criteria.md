# 验收判据与用例归属

本页保留备份窗口的验收判据和用例落点。执行记录与证据留在对应 PR/任务，不写进本页。

## 判据

| 判据 | 可观察结果 | 用例落点 |
|---|---|---|
| 备份页逐项读取 | 策略、运行、目标与失败域、演练与差异项四类视图逐项可读，状态等于内核对象 | `tests/unit/page/read.test.js`（`BACKUP-TC-1`） |
| 来源与差异 | 四项带来源类型与来源；差异项带计算源、规则与输入运行；引用无对象时给原因 | `tests/unit/page/sources.test.js`（`BACKUP-TC-1`） |
| 渲染 | 渲染后的四项视图、陈旧标记、原因与入口表单默认值 | `tests/unit/page/render.test.js`（`BACKUP-TC-1`） |
| 分页 | 按控制面游标读完全部策略页后一次渲染 | `tests/unit/page/pagination.test.js`（`BACKUP-TC-1`） |
| 策略写入 | 创建与修改策略的字段、所有者由控制面写入、命中他人应用被拒、非法字段在窗口内拒绝 | `tests/unit/policy/write.test.js`、`write-render.test.js`（`BACKUP-TC-72`） |
| 策略提交 | 提交被接受/被拒绝后页面呈现 | `tests/unit/policy/submit.test.js`（`BACKUP-TC-72`） |
| 修改授权 | 修改入口按会话与所有者授予，越权提交被拒且字段不变 | `tests/unit/policy/ownership.test.js`、`ownership-render.test.js`（`BACKUP-TC-73`） |
| 恢复结果 | 四项全等判成功、四项任一单独不一致判失败、作业报失败、缺基线/缺观测值；写请求只含恢复作业 | `tests/unit/restore/verification.test.js`、`verification-render.test.js`（`BACKUP-TC-69`） |
| 恢复到新实例 | 默认提交恢复到新实例的请求；结果投影呈现新应用/新卷与源对象 | `tests/unit/restore/new-instance.test.js`、`new-instance-render.test.js`（`BACKUP-TC-74`） |
| 原地恢复 | 原地声明与停机门、运行中拒绝、停机后接受；结果投影呈现源对象 | `tests/unit/restore/in-place.test.js`、`in-place-render.test.js`（`BACKUP-TC-75`） |
| 恢复点 | 失败运行不列为恢复点；只有失败运行时入口不可用 | `tests/unit/restore/points.test.js`、`confirmation.test.js`（`BACKUP-TC-76`） |
| 演练失败 | 失败原因与差异项；备份不标成功；演练动作提交 | `tests/unit/drill/failure.test.js`、`failure-render.test.js`（`BACKUP-TC-71`） |
| 失败域 | 同失败域预检拒绝、快照不当备份、失败域无法判定的提示 | `tests/unit/drill/failure-domain.test.js`、`failure-domain-render.test.js`（`BACKUP-TC-70`） |
| 演练来源 | 演练只使用最近成功运行、差异项与提交请求 | `tests/unit/drill/from-policy.test.js`（`BACKUP-TC-76`） |
| 声明 | 声明不含组件依赖，可独立装载 | `declaration_test.go`（`KOSD-AC-72`） |
| 资产与打包 | 资产集合、路径顺序与磁盘字节一致；清单等于声明、归档条目与摘要、可验证、确定性、内核解析 | `assets_test.go`、`pack_test.go`（`SDK-C-4`、`KOSD-C-17`） |
| 打包入口退出码 | 成功、帮助（0）、坏参数（2）、写入失败（1）的输出与退出码 | `cmd/kos-backup-pack/main_test.go` |
| 装载/卸载契约 | 装载与卸载的契约证据（不计覆盖率） | `tests/integration/install/install_test.go`（`KOSD-TC-155`） |

`BACKUP-TC-74/75/76` 的用例只断言窗口发出的请求和读到的结果投影；新建应用/卷、源对象与 PVC 的实际保留由控制器测试和独立运行证据承担，不以夹具代替。

## 用例边界

- 单测是覆盖率的唯一来源；`tests/integration` 需要完整装载路径，保留为契约证据，不计入覆盖率。
- 浏览器侧用例用 `node --test` 运行，控制面由用例内的假实现按控制面 API 的路由回答；Go 单测直接读嵌入资产与打包结果。
- 页面数据面的断言不等于桌面渲染，也不等于备份 worker 的真实运行。
