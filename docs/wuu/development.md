# 开发、测试与发布

## 仓库结构

```text
cmd/tq/                 CLI 入口
internal/cli/           选项解析与运行
internal/format/        JSON、TOML、YAML 和 CSV 转换
internal/libjq/         到 libjq 的 CGO 桥接
third_party/            内置的 jq 1.8.1 源码
docs/<lang>/            按语言划分的文档
install.sh              Unix 安装程序
install.bat             Windows 安装程序
```

## 构建

```bash
make          # 构建 libjq 和 bin/tq
make test     # 单元测试
make cover    # 测试；覆盖率低过 100% 就失败
make clean
```

`internal/libjq` 包牢 `libjq`，因为 `tq` 用真正个 jq 引擎执行过滤器。箇就是语言搭 jq 1.8.1 保持兼容个原因。

## 测试

项目要求 Go 包达到 **100%** 语句覆盖率：

```bash
make cover
```

CI 勒每次向 `master` 推送搭发出拉取请求个辰光执行同一个目标。

## 发布

**Release** 工作流：

1. 手动用 `v0.0.1` 箇种版本启动个辰光创建标签，或者由推送个 `v*` 标签触发。
2. 运行测试。
3. 为 Linux、macOS 搭 Windows 个 amd64 搭 arm64 构建发布二进制。
4. 发布包含以下文件的 GitHub Release：
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## 许可证

`tq` 以 **MIT 许可证** 发布。请看 [LICENSE](../../LICENSE).

`tq` 内嵌 jq 1.8.1，后者同样用 MIT 许可证。请看 [NOTICE](../../NOTICE).
