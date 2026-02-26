# gopboard

将远程服务器的文本同步到 macOS 本地剪贴板。

在本地监听 `127.0.0.1:22222`，接收 TCP 连接发送的文本并写入系统剪贴板（NSPasteboard）。配合 SSH RemoteForward，可以在远程服务器上直接复制内容到本地剪贴板。

## 编译

```bash
make build
```

## 部署

安装为 LaunchAgent（开机自启、崩溃自动重启）：

```bash
make install
```

卸载：

```bash
make uninstall
```

## 日志

```bash
# 标准输出
tail -f /tmp/gopboard.out

# 错误输出
tail -f /tmp/gopboard.err
```

## SSH RemoteForward 配置

编辑 `~/.ssh/config`，为目标服务器添加端口转发：

```
Host myserver
    HostName 1.2.3.4
    RemoteForward 22222 127.0.0.1:22222
```

连接后，在远程服务器上即可通过 TCP 发送文本到本地剪贴板：

```bash
echo "hello" | nc -q0 127.0.0.1 22222
```

## License

MIT
