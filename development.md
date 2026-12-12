# 构建、测试与覆盖率

本页保留开发入口。读者上手与安装见 [README.md](README.md) 和 [usage/install.md](usage/install.md)。

## 命令

```sh
make build        # 产出 dist/kos-backup-<version>.tar.gz，并打印摘要
make verify       # gofmt + go vet + 模块语法检查
make unit         # Go 单测 + 浏览器侧单测
make gate-test    # 覆盖率门自身的 lcov 校验判例
make integration  # 需要装载路径的契约证据，不计入覆盖率
make coverage     # 覆盖率门：Go 语句、Node 行，均 ≥80%
make test         # 全量本地入口：unit + integration
```

## 覆盖率

覆盖率用同一命令给出两版数值，报告写在 `dist/coverage/`：

```sh
make coverage
```

- Go 按自有生产包（根包与 `cmd/kos-backup-pack`）的语句计，逐文件列出命中/总数，覆盖 `declaration.go`、`assets.go`、`pack.go` 与打包入口。`tests/integration` 需要完整装载路径，保留为契约证据，不计入。
- Node 按 `assets/**/*.js` 的行计，逐文件列出命中/总数。测试以 `--test-coverage-include-all` 运行，未被测试加载的生产模块由工具本身给出 `0/N` 并计入分母；报告缺少、重复、空 `SF`、源记录外的计数、格式错误或多出生产清单外的记录都会让门禁失败，没有手填行数的通道。需要 Node 26.7 或更新版本；校验判例见 `hack/coverage_gate_test.sh`。
- 测试与生成代码不在生产源码清单内。

## 源码布局

| 路径 | 内容 |
|---|---|
| `declaration.go`、`pack.go`、`assets.go` | 声明、打包与资产集合 |
| `cmd/kos-backup-pack/` | 打包命令入口 |
| `assets/app/` | 窗口的浏览器侧模块与样式 |
| `tests/unit/` | 浏览器侧单测（按 `page`、`policy`、`restore`、`drill` 分组） |
| `tests/integration/install/` | 装载/卸载契约证据 |
