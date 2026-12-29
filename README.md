# kit-list-ips

列出本机所有非回环 IPv4 地址及出口 IP 的 Go 命令行工具。零外部依赖（纯标准库）。

## 使用

```bash
./kit-list-ips
```

输出示例：

```
🌐 本机所有 IPv4 地址:
  192.168.1.100
  10.8.0.2
```

出口 IP 通过 UDP 连接 `8.8.8.8:53` 获取（不实际发包，毫秒级），仅当其不在本地地址列表中时才追加显示。

## 构建

```bash
./build.sh
```

产出当前平台二进制 `kit-list-ips`，并交叉编译 darwin/arm64 到 `bin/kit-list-ips-xos-arm`。

版本号通过 ldflags `-X main.version=<值>` 注入，`--version` 查看当前二进制版本。

## 部署

```bash
./upload.sh
```

将二进制并行 SCP（最多 5 个任务）到 `upload.sh` 中配置的主机列表。
