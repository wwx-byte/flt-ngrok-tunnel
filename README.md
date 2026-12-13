# flt-ngrok-tunnel

用 ngrok 官方 Go SDK 将内网 HTTP 服务发布到账号分配的固定 HTTPS 域名。独立程序，与薪资管理系统分别运行；服务器无需安装 Go、ngrok CLI、apt 软件或使用 sudo。

## 准备 ngrok 账号

在 [ngrok 控制台](https://dashboard.ngrok.com/) 选择 **Share Localhost**，从 **Your Authtoken** 获取 Token，从 **Domains** 复制账号分配的域名。使用账号已有的免费域名，不需要购买域名。

Token 只填写在服务器配置中，不要提交到 GitHub 或发到公开日志。

## 下载与部署

在薪资系统所在服务器，用当前普通用户执行：

```sh
mkdir -p ~/app/flt-ngrok-tunnel
cd ~/app/flt-ngrok-tunnel

case "$(uname -m)" in
  x86_64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  *) echo '不支持的 CPU 架构'; exit 1 ;;
esac
curl -fLO "https://github.com/wwx-byte/flt-ngrok-tunnel/releases/latest/download/tunnel-linux-$arch"
curl -fLO https://github.com/wwx-byte/flt-ngrok-tunnel/releases/latest/download/tunnel.example.json
curl -fLO https://github.com/wwx-byte/flt-ngrok-tunnel/releases/latest/download/SHA256SUMS
sha256sum --ignore-missing -c SHA256SUMS
chmod +x "tunnel-linux-$arch"
mv "tunnel-linux-$arch" tunnel
cp -n tunnel.example.json tunnel.json
chmod 600 tunnel.json
vi tunnel.json
```

把配置中的 Token 和域名改为自己的值。隧道和工资服务在同一台服务器时，保留下面的 upstream：

```json
{
  "authtoken": "填写你的 ngrok Authtoken",
  "url": "https://你的账号域名.ngrok-free.app",
  "upstream": "http://127.0.0.1:8766"
}
```

先运行 `./tunnel`，看到“隧道已连接”后，用外网浏览器打开配置中的 HTTPS 地址，确认工资系统能访问。按 Ctrl+C 停止，再后台运行：

```sh
nohup ./tunnel > tunnel.log 2>&1 < /dev/null &
echo $! > tunnel.pid
```

查看日志用 `tail -n 50 tunnel.log`，停止用 `kill "$(cat tunnel.pid)"`。退出 SSH 后程序继续运行；服务器重启后需要重新启动。更新时先停止程序，再下载、校验和替换二进制，保留自己的 `tunnel.json`。

默认读取**二进制所在目录**的 `tunnel.json`，与启动时的工作目录无关。也可以指定 `./tunnel -config /完整路径/tunnel.json`。环境变量 `NGROK_AUTHTOKEN` 可以覆盖配置里的 Token；`./tunnel -version` 查看版本。

## 工资系统配置

将工资系统的 `PAYROLL_PUBLIC_ORIGIN` 改成上述完整 HTTPS 地址，并重启工资系统。保持工资系统自身的登录和员工身份校验。程序使用 SDK 原生转发，保留公网 Host 和转发协议头。

如果工资条还需要在钉钉内免登或跳转，请同步检查钉钉后台对应的回调地址和域名配置；能否通过钉钉域名验证，需要按实际应用类型验证。

免费计划仍有流量、请求数和浏览器首次访问提示等限制，详见 [ngrok 免费计划说明](https://ngrok.com/docs/pricing-limits/free-plan-limits)。域名来自账号，程序必须持续运行且服务器可以连接 ngrok。它不会为账号申请新域名，也不会绕过账号额度或访问提示。

## 开发与发布

使用 `go.mod` 指定的 Go 版本（Go 可自动下载工具链）：

```sh
go mod download
go vet ./...
go test -race ./...
go build -o release/tunnel .
```

GitHub Actions 与薪资工程一样，在 main、PR 和版本标签时验证并构建 Linux amd64 / arm64 独立二进制。推送 `v*` 标签后自动创建 Release，附两个二进制、示例配置及 SHA256SUMS；服务器仅下载运行，无需编译。示例配置不含真实凭据。

```sh
git tag -a v0.1.0 -m 'v0.1.0'
git push origin v0.1.0
```
