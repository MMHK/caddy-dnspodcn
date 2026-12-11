# Caddy2 DNSPod.cn DNS Provider Module

[![Build Status](https://img.shields.io/travis/mmhk/caddy-dnspodcn?style=flat-square)](https://travis-ci.org/mmhk/caddy-dnspodcn)
[![Go.Dev reference](https://img.shields.io/badge/go.dev-reference-blue?logo=go&logoColor=white&style=flat-square)](https://pkg.go.dev/github.com/mmhk/caddy-dnspodcn)
[![Go Report Card](https://goreportcard.com/badge/github.com/mmhk/caddy-dnspodcn?style=flat-square)](https://goreportcard.com/report/github.com/mmhk/caddy-dnspodcn)
[![Release](https://img.shields.io/github/release/mmhk/caddy-dnspodcn.svg?style=flat-square)](https://github.com/mmhk/caddy-dnspodcn/releases)

Caddy DNS provider module for DNSPod (基于腾讯云 DNSPod API 3.0)。

> **Legacy 版本線（v1.1.0）**：此分支使用 Caddy `v2.8.4` / libdns `v0.2.2`，只適用於 Caddy `v2.8.x`–`v2.9.x`。
> Caddy `v2.10+` 請使用 `v1.2.0+`（libdns v1）。

## 版本支援

- Caddy `v2.8.0` – `v2.9.1`
- Caddy `v2.10.0+`：不支援（libdns v1 會造成編譯失敗）
- libdns `v0.2.2`
- `github.com/mmhk/dnspodcn` `v1.1.0`
- 建議只使用 Caddyfile 設定；舊版 JSON provisioning 不保證可用

## 功能特点

- 支持 Let's Encrypt / ZeroSSL ACME DNS-01 挑战
- 使用腾讯云 CAM 密钥 (SECRET_ID / SECRET_KEY) 进行认证
- 支持全局 `acme_dns` 配置，所有站点自动使用 DNS 挑战
- 自动清理 ACME 挑战记录，避免残留

## 安装

安装 [xcaddy](https://github.com/caddyserver/xcaddy)

```shell
go get -u github.com/caddyserver/xcaddy/cmd/xcaddy
```

使用 `dnspodcn` 模块重新编译 Caddy（Legacy 請指定 `v1.1.0`）

```shell
xcaddy build v2.9.1 --with github.com/mmhk/caddy-dnspodcn@v1.1.0
```

## 配置

### 认证方式

本模块使用腾讯云访问密钥进行认证，需要在 [腾讯云控制台](https://console.cloud.tencent.com/cam/capi) 获取：

- `SECRET_ID`: 访问密钥 ID
- `SECRET_KEY`: 访问密钥 Secret

### Caddyfile 配置

**单站点配置：**

```caddy
tls {
  dns dnspodcn {
    secret_id {env.DNSPOD_SECRET_ID}
    secret_key {env.DNSPOD_SECRET_KEY}
  }
}
```

**全局配置（所有站点使用 DNS 挑战）：**

```caddy
{
  acme_dns dnspodcn {
    secret_id {env.DNSPOD_SECRET_ID}
    secret_key {env.DNSPOD_SECRET_KEY}
  }
}
```

**快捷配置（位置参数）：**

```caddy
tls {
  dns dnspodcn {env.DNSPOD_SECRET_ID} {env.DNSPOD_SECRET_KEY}
}
```

### JSON 配置

```json
{
  "module": "acme",
  "challenges": {
    "dns": {
      "provider": {
        "name": "dnspodcn",
        "secret_id": "YOUR_SECRET_ID",
        "secret_key": "YOUR_SECRET_KEY"
      }
    }
  }
}
```

### 配置参数

| 参数 | 说明 |
|------|------|
| `secret_id` | 腾讯云访问密钥 ID |
| `secret_key` | 腾讯云访问密钥 Secret |

## 环境变量

可以通过环境变量配置认证信息：

```caddy
tls {
  dns dnspodcn {
    secret_id {env.DNSPOD_SECRET_ID}
    secret_key {env.DNSPOD_SECRET_KEY}
  }
}
```

设置环境变量：

```shell
export DNSPOD_SECRET_ID="your_secret_id"
export DNSPOD_SECRET_KEY="your_secret_key"
```

## 进阶配置

### 调整 DNS 传播超时时间

默认 DNS 传播可能需要一些时间，可以调整超时：

```caddy
tls {
  dns dnspodcn {env.DNSPOD_SECRET_ID} {env.DNSPOD_SECRET_KEY}
  propagation_timeout 5m
}
```

### 调试模式

开启调试日志查看详细信息：

```caddy
{
  debug
}

your-domain.com {
  tls {
    dns dnspodcn {env.DNSPOD_SECRET_ID} {env.DNSPOD_SECRET_KEY}
  }
}
```

## 相关链接

- [腾讯云 DNSPod API 文档](https://cloud.tencent.com/document/api/1427/56194)
- [腾讯云 CAM 密钥管理](https://console.cloud.tencent.com/cam/capi)
- [Caddy DNS 插件列表](https://caddyserver.com/docs/modules/dns.providers)
- [libdns](https://github.com/libdns/libdns)
