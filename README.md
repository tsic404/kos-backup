# kos-backup

KOS 系统应用：备份窗口。它提供备份策略、运行、目标与失败域、演练与差异项的只读视图，以及恢复与演练的提交入口；备份与恢复作业由 `kosd` 控制器执行。以独立扩展包装载，应用是 UI-only：没有自有数据面，也没有后端，窗口只经控制面 API 读写。

设计依据：`tsic/kos-design` 的 `kos-backup/`（内部资料，需授权访问；本页的上手步骤不依赖它）。

## 前置

- 可用的 KOS 控制面与桌面（`kos-dashboard`）。
- 控制面节点的 `/var/lib/kosd/packages` 可用：安装从该目录读取包；本页在安装步骤投递本次归档。
- 控制面安装时给出了备份镜像与备份根目录（`kosadm install --backup-image ... --backup-root ...`）。缺省时控制面没有可运行的备份 worker，策略不会执行，页面会给出不可用原因。
- 至少有一个可写的备份目标与 Member 及以上角色；窗口声明的 `requiredRole` 是 `Member`。
- 打包投递、安装与清理只用于隔离、干净、可复位的试用环境；包目录或系统组件已有同名制品时停止，不覆盖、不清理既有资源。

## 最短使用

```sh
make package
```

预期输出（归档与摘要，本版实测值）：

```text
dist/kos-backup-0.1.0.tar.gz sha256:45a69b0cc8b30a5722ac4e4032493deb9b1dcc299751aff7ad725ec860f982b8
```

同一命令写出 `dist/kos-backup-0.1.0.tar.gz.digest`。合入 `main` 或推送 `v*` 标签后，CI 的 `publish` 作业把同一包与 `.digest` 发布到 `ghcr.io/tsic404/kos-backup`（标签 `main`、`sha-<提交短码>` 或标签名），可用 `oras pull ghcr.io/tsic404/kos-backup:<tag>` 取回。

在隔离环境先确认包目录与系统组件没有同名制品；存在时停止，不要覆盖。然后把归档放进控制面节点的包目录，再按打印的摘要创建系统组件：

```yaml
apiVersion: kos.tsic.top/v1beta1
kind: SystemComponent
metadata:
  name: kos-backup
spec:
  package:
    reference: kos-backup-0.1.0.tar.gz
    digest: sha256:45a69b0cc8b30a5722ac4e4032493deb9b1dcc299751aff7ad725ec860f982b8
```

组件 `phase: Ready` 后，从桌面打开「备份」。预期看到四个视图：策略、运行、目标与失败域、演练与差异项；每项带来源类型与来源。策略与运行仍逐项渲染；目标未配置时该目标项显示未配置并给出原因，不以空表表示正常。

完整安装、卸载与排查见 [usage/install.md](usage/install.md)。

## 边界

- 恢复默认到新实例；原地恢复必须显式声明并停机。首页不给原地恢复的快速示例，危险动作只在隔离环境中验证。
- 不把快照宣传成备份（`KOSD-F-12`）；不删除源数据、不绕过恢复流程、不实现存储后端或复制协议。
- 本产品无自有数据面：策略、运行与恢复由内核对象承载，窗口只读投影并提交动作（`KOSD-C-12`、`KOSD-C-73`）。
- 不自行判定成功：恢复结果按控制面返回的阶段、基线与观测值展示；四项不一致即失败并列出差异（`KOSD-C-42`）。
- 演练只取最近一次成功运行，不能改选；恢复点只列成功运行，失败运行从不作为恢复点。

## 验证状态

- 受测基线：k3d + k3s v1.31.5；控制面 `kosd@66dcbc85`，安装 `kosadm@597cdca`；运行观察的扩展包来自基线 `e9b61d0dbdc75c3328a7949c38f50c7bd5a73241`，当前 head 只改 Markdown。
- 当前 head 打包：`make package` → `sha256:45a69b0cc8b30a5722ac4e4032493deb9b1dcc299751aff7ad725ec860f982b8`，与基线内容同摘要。
- 已实测（基线运行，转录）：组件 `Ready`；`GET /api/v1/apps` 返回 `kos-backup` 的 App 清单（控制面投影，不是桌面渲染）。
- 未验证：桌面窗口渲染、隔离演练与恢复到新实例。缺失前置：桌面会话、可运行备份 worker 与目标存储。

## 文档

- 安装、卸载与排查：[usage/install.md](usage/install.md)
- 制品、页面模型与模块职责：[reference.md](reference.md)
- 验收判据与用例归属：[verification/criteria.md](verification/criteria.md)
- 用户终点与证据形式（含隔离演练/恢复）：[verification/uat.md](verification/uat.md)
- 构建、测试与覆盖率：[development.md](development.md)

## 兼容旧入口

旧首页标题保留为跳转锚；内容已迁到右侧权威正文。

| 旧锚 | 新落点 |
|---|---|
| <a id="制品"></a>制品 | [reference.md#制品](reference.md#制品) |
| <a id="构建与测试"></a>构建与测试 | [development.md#命令](development.md#命令) |
| <a id="测试"></a>测试 | [verification/criteria.md](verification/criteria.md) |
