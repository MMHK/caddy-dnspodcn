# Caddy + dnspod 插件：ACME DNS-01 TXT 記錄不會自動清理問題

## 問題描述

在使用 Caddy 搭配 **caddy-dns/dnspod** 插件進行 Let's Encrypt / ZeroSSL 等 CA 的 **DNS-01 挑戰** 時，出現以下常見症狀：

- 證書申請 / 續期成功後，DNSPod 控制台中仍殘留大量 `_acme-challenge.你的域名` 的 TXT 記錄。
- 每次新申請或續期時，**插件不會主動刪除舊的同名 TXT 記錄**，導致舊記錄持續累積。
- 累積過多後可能造成：
  - DNSPod 記錄數量上限問題
  - Let’s Encrypt 查詢 TXT 時 response 過大被拒
  - Propagation 檢查異常或申請失敗
- CleanUp 階段經常無效：log 中可能出現 `no memory of presenting a DNS record ...` 或 `cleaning up solver` 相關錯誤，但實際上並未刪除記錄。

這是 **caddy-dns/dnspod** 插件（基於 libdns/dnspod）的已知限制 / bug，目前維護度不高，GitHub 上相關 issue 很少被積極回應。

## 影響範圍

- **Present 階段**：通常能新增或覆蓋 TXT 記錄 → 驗證大多成功
- **CleanUp 階段**：呼叫 `DeleteRecords` 失敗或根本沒被正確執行 → 舊記錄不刪
- 即使驗證成功，插件也不會在下次 Present 前**主動全清或精準刪除**舊 `_acme-challenge` 記錄（不像 cloudflare、route53 等成熟插件）

## 目前確認的症狀

1. 申請完證書後，手動檢查 DNSPod → 看到一堆舊 TXT 記錄殘留
2. 重複續期多次 → 記錄越堆越多
3. 有時因舊記錄干擾，導致 propagation 判斷失敗或申請卡住

## 解決方案與 Workaround（由推薦度排序）

### 1. 短期最可靠：手動清理（推薦先做）

- 登入 DNSPod 控制台 → 域名管理 → 解析記錄
- 搜尋 `_acme-challenge` → 全選 → 刪除所有相關 TXT 記錄
- 刪除後立即 `caddy reload` 或重啟 Caddy 重新觸發申請
- 這些記錄留著不影響當前證書使用，但會讓 DNS 變亂，建議每次申請前先清一次

### 2. Caddy 配置調整（緩解但非治本）

```caddy
your.domain.com {
    tls {
        dns dnspod {env.DNSPOD_API_TOKEN}
        propagation_timeout 10m     # 給更多時間等 DNS 傳播（或設 5m / 15m）
        # propagation_timeout -1    # 完全跳過 propagation 檢查（小心，可能導致驗證不準）
    }
    ...
}
```

- Token 格式通常為 `APP_ID,APP_TOKEN`

### 3. Debug 確認問題

開啟 debug 模式觀察 log：

```caddy
{
    debug
}

your.domain.com { ... }
```

關注關鍵字：
- `cleaning up solver`
- `DeleteRecords`
- `no memory of presenting`
- `error` 在 cleanup 階段

如果看到 cleanup 失敗或沒被呼叫 → 確認是插件問題

### 4. 進階自訂（需要開發）

- Fork https://github.com/caddy-dns/dnspod
- 修改 Present 方法：先呼叫 `DeleteRecords` 刪除所有匹配 `_acme-challenge` 的 TXT，再新增新記錄
- 使用 xcaddy build 自訂版 Caddy
  ```
  xcaddy build --with github.com/你的fork/caddy-dns/dnspod@...
  ```

### 5. 長期推薦：更換 DNS 提供商或插件

| 推薦順序 | 插件 / 提供商       | 優點                                   | 備註                          |
|----------|----------------------|----------------------------------------|-------------------------------|
| 1        | Cloudflare           | CleanUp 穩定、先刪後加、維護度最高     | 建議 NS 切過去或 CNAME 委託   |
| 2        | Aliyun DNS           | 有 fork 版維護，部分人使用正常         | caddy-dns/aliyun              |
| 3        | 其他成熟 libdns 插件 | route53、digitalocean 等               | 視你的域名歸屬                |
| -        | 繼續用 dnspod        | 能用但麻煩，手動清理頻率高             | 不推薦長期使用                |

## 總結建議

- **現在**：先手動去 DNSPod 把所有 `_acme-challenge` TXT 刪除 → 讓 Caddy 正常跑
- **未來**：強烈建議遷移到 Cloudflare DNS（插件最穩，自動清理幾乎 100% 成功）
- 如果你有 debug log（尤其是 `tls.obtain` / `cleaning up solver` 那段），貼出來可以更精確診斷

**相關資源**
- Caddy DNS 插件列表：https://caddyserver.com/docs/modules/dns.providers
- dnspod 插件 repo：https://github.com/caddy-dns/dnspod
- Certmagic（Caddy 底層 ACME 庫）：https://github.com/libdns/libdns

最後更新：基於 2026 年已知情況，dnspod 插件仍未有重大修復。