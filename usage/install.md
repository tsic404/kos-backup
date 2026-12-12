# 安装、卸载与排查

本页给出把备份窗口装进 KOS 的完整步骤。最短示例见 [../README.md](../README.md)。

## 前置

- 控制面已安装并可达；桌面（`kos-dashboard`）已装载。
- 控制面节点的 `/var/lib/kosd/packages` 是安装读取包的目录；`reference` 写目录内的文件名。
- 控制面已配置备份镜像与备份根目录。安装命令的对应参数是：

  ```sh
  kosadm install ... --backup-image <digest-pinned image> --backup-root <host directory>
  ```

  这两个输入属于平台安装，不属于本仓；缺省时策略无法运行，窗口会显示不可用原因。
- 备份目标与应用数据卷由控制面管理。演练与恢复只能对隔离、可复位的环境执行。
- 打包投递、安装与清理只用于隔离、干净、可复位的试用环境；包目录或系统组件已有同名制品时停止，不覆盖、不清理既有资源。

## 打包

```sh
make package
```

`make build` 是 `make package` 的别名。命令写出 `dist/kos-backup-<version>.tar.gz` 并打印该路径与 `sha256:` 摘要。归档只有 `manifest.json`、`assets/<path>` 与 `digest` 三类条目，摘要覆盖清单与全部 UI 资产。

## 安装

1. 先确认包目录与系统组件没有同名制品；存在时停止，不要覆盖：

   ```sh
   test ! -e /var/lib/kosd/packages/kos-backup-0.1.0.tar.gz
   ```

   确认后把归档复制到控制面节点的包目录：

   ```sh
   install -m 0644 dist/kos-backup-0.1.0.tar.gz /var/lib/kosd/packages/
   ```

2. 创建系统组件：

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

3. 等组件 `phase: Ready`、`PackageVerified=True`、`ContributionsLoaded=True`。

4. 从桌面打开「备份」。窗口是 UI-only：它没有后端进程，读的是控制面对象与页面投影。

## 卸载

删除本次测试创建的系统组件。若组件在本示例之前已存在，不要用它充当测试对象或清理对象。本包只声明 `apps` 贡献并声明卸载时撤下；策略、运行与恢复对象归控制面，不随窗口卸载删除。测试策略和恢复点只清理本次创建的对象，不直接删除源数据。

## 排查

| 现象 | 检查 |
|---|---|
| 页面不出现 | 组件是否 `Ready`；桌面是否已装载；包目录是否映射进了控制面节点。 |
| 策略无法运行 | 控制面安装是否给了 `--backup-image` 与 `--backup-root`；目标是否已配置。 |
| 目标或来源不可观察 | 页面会给出原因；先确认控制面能读到策略、运行与目标对象。 |
| 演练失败 | 页面列出差异项与原因；快照不等于备份，失败不会被标成成功。 |
| 恢复入口被拒 | 原地恢复要求显式声明并停机；运行中的应用会被拒绝。 |
