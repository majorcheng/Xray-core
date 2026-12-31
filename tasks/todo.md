# 任务清单

## 2026-12-31 跟进上游 `b1ed35bd` / `v26.12.31`

- 目标：将官方 `XTLS/Xray-core` `main` 同步到 `b1ed35bdafa1625a8764fe8df95009fc66df0841`（精确标签 `v26.12.31`，相对共同基线 `dac0d69e` 新增 12 个提交），同步更新版本号至 `26.12.31`，并保留本仓 Champion、Observatory、XHTTP 流质量观测、HTTP/REALITY/reload 与 `-pidfile` 等全部定制能力。
- 基线：本地 `main` 与 `origin/main` 均为 `d89b2238`；共同基线 `dac0d69e`；上游新增 12 个提交、85 个文件（+7193/-2547）。
- 上游范围：Finalmask 新增 TCP/UDP `tsudoku` 并移除 `sudoku`（`fcb1f685` / `#7531`）；WireGuard 与 MASQUE 出站在 sniffing 后修正 UDP 响应源地址（`d58322b5` / `#7823`）；`common/uuid.ParseString` 支持 `:abcd` 四位十六进制后缀覆盖 `vlessRoute`（`15d4c841` / `#7817`）；`common/http2` Chromium 拟态改为静默超 10s 后随下一帧发送 `prefacePing` 并按 5s 延迟补发小窗口 `WINDOW_UPDATE`，`common/net` 移除 `ChromeH2KeepAlivePeriod`、新增 `SafariH2KeepAlivePeriod = 45s`，`tls.BrowserKeepAlivePeriod` 按浏览器返回保活周期，`grpc` 默认 `ReadIdleTimeout = -1`，`splithttp`/`masque` 保留负数 `ReadIdleTimeout` 语义（`8f054468` / `#7832`）；新增纯 Go `common/websocket` 替换 `gorilla/websocket`，从 `go.mod`/`go.sum` 移除 `github.com/gorilla/websocket v1.5.3`，`common/utils/browser.go` 与 `httpupgrade` 区分 `ws`/`wss` 伪装请求头（`1b02833e` / `#7835`）；XDRIVE Google Drive 后端修复（`2d8cff74` / `#7836`）；新增纯 Go `common/dbwire`（PostgreSQL/MySQL/SCRAM/Redis），XDRIVE 新增 `"db"` 服务、统一 `endpoint` 并在 DB/S3 使用 WAL 游标（`8aedd6d4` / `#7811`）；`ProcessNameMatcher` 对 `ErrProcessNotFound` 降为 Info 日志并修正拼写（`c02d6ac5` / `#7840`）；3 笔 `README.md` 链接更新（`62e469ec`、`d7ddd17c`、`d7ba5526`）；版本提交 `v26.12.31`（`b1ed35bd`）将 `common/version/version.go` 从 `26.12.22` 更新至 `26.12.31`。
- 兼容性与部署影响：`go.mod`/`go.sum` 移除 `github.com/gorilla/websocket v1.5.3`，无新增外部依赖，无既有自用配置契约破坏。
- 隔离目录：`/tmp/xray-core-upstream-sync-20261231-b1ed35bd`（detached worktree，合入后已移除）。
- 冲突预判：`git merge-tree --write-tree` 预测 0 处文本冲突，交集文件 3 个（`infra/conf/transport_method.go`、`infra/conf/transport_test.go`、`transport/internet/splithttp/dialer.go`）；实际一致。

### 合流与兼容处理

- 合并提交：`b8629b24`，父提交为本地 `d89b2238` 与官方 `b1ed35bd`（`v26.12.31`），零文本冲突自动合入全部 85 个文件。
- 交集文件定制核验：`infra/conf/transport_method.go` 保留 `SplitHTTPConfig.Build()` 本仓默认 XMux（`maxConcurrency=8..16`、`hMaxRequestTimes=600..900`、`hMaxReusableSecs=2400..3200`）并与上游 `XDriveConfig` 共存；`infra/conf/transport_test.go` 同时保留本仓 `TestTLSConfigAllowInsecure`、`TestSplitHTTPConfigDefaultXmux` 与上游 `TestXDrive*`；`transport/internet/splithttp/dialer.go` 保留 `dialStreamWithQuality`、`beginQUICQuality`/`quality.track`、`IsFreshQualityProbe`、`DownloadSettings.OutboundQuality` 与 `WaitReadCloser.Fail` 定制并合入上游 `ReadIdleTimeout: keepAlivePeriod`。
- 符号与依赖核验：全仓 `git grep` 确认无遗留 `gorilla/websocket`、`finalmask/sudoku`、`ChromeH2KeepAlivePeriod` 或 `26.12.22` 代码引用；`go.mod`/`go.sum` 及 `transport/internet/finalmask/tsudoku/`、`transport/internet/xdrive/config.{proto,pb.go}` 与上游 `b1ed35bd` 完全一致。
- 伴随审查修复提交：`4e639a81`，修复 4 项 P1 风险并清理 1 处死代码：`common/http2/transport.go` + `transport/internet/splithttp/quality.go` 在 `closeForError` 非本地强关前透传错误到 `streamQualityConn.NoteTransportError`；`proxy/http/client.go` 为 `cachedH2` 补上 `ReadIdleTimeout: tls.BrowserKeepAlivePeriod(browser)`；`transport/internet/finalmask/tsudoku/conn_tcp.go` 修复 `<64B` 小缓冲读在 `io.EOF` 截断 `c.extra` 尾部明文；`transport/internet/browser_dialer/dialer.go` 将 `CheckOK` 改为 `io.ReadAtLeast(conn, b, 2)` 并在 `dialWithBody` 写失败时关闭连接；`transport/internet/reality/reality.go` 清理 6 行旧 `crypto.RandBetween` 注释死代码，并补齐 4 组确定性回归单测。
- 相对新基线 `b1ed35bd` 的本地补丁集（更新本记录前）为 116 个文件（+13310/-504）。

### 验证记录

环境：Linux linux/amd64、Go 1.27.5；使用 `-count=1`。

- 版本号核验：`go run ./main version` 输出 `Xray 26.12.31 (Xray, Penetrates Everything.) Custom (go1.27.5 linux/amd64)`；本地已拉取官方 `v26.12.31` tag（指向 `b1ed35bd`），未改写其指向，`origin` 当前无任何 tag。
- 构建、格式与生成文件：`go build ./...`、`go test -run '^$' ./...`、`go run ./infra/vformat/main.go -mode check -pwd ./`、`go run ./infra/vprotogen -mode check -pwd ./` 与 `git diff --cached --check` 全部通过。
- 上游受影响包 `-race`：`./common/version ./common/uuid ./common/utils ./common/net ./common/http2/... ./common/websocket/... ./common/dbwire/... ./infra/conf/... ./proxy/masque/... ./proxy/wireguard ./transport/internet ./transport/internet/finalmask/tsudoku/... ./transport/internet/browser_dialer ./transport/internet/grpc/... ./transport/internet/masque/...`、`./app/dns -run 'Test(DoH|Local|Hosts|Fake|New)'`、`./transport/internet/tls -skip '^TestECHDial'`、`./transport/internet/xdrive -skip '^TestLive'`、`./transport/internet/websocket` 与 `./transport/internet/httpupgrade`（跳过动态证书 OCSP 竞态用例 `Test_listen(WS|HTTPUpgrade)AndDial_TLS`）全部通过；`./transport/internet/websocket` 与 `./transport/internet/httpupgrade` 全包非 `-race` 功能测试全部通过。
- 本仓核心定制包 `-race`：`./common/session ./common/log ./app/dispatcher ./app/observatory/... ./app/metrics ./app/router/command ./core ./main/... ./proxy/freedom ./proxy/http ./proxy/vless/... ./transport/internet/reality`、`./app/proxyman/outbound -skip '^TestTagsCache$'`、`./app/router -skip '^TestChinaSites$'`、`./transport/internet/splithttp -run 'Test(QUICQuality|StreamQuality|BrowserOfFingerprint)'`（含新增 `h2 lost ping reports failure`、`h2 explicit close does not report failure`、`TestH2TunnelFirefoxKeepAlive`、`TestTCPConnSmallBufferReadAtEOF`、`TestCheckOKHandlesSplitFrameWithoutConsumingNextFrame`、`TestDialWithBodyClosesConnOnWriteFailure`）全部通过；`./transport/internet/splithttp -skip '^Test_Dial_DownloadSettingsWithoutAddress$'` 非 `-race` 功能测试全部通过。
- 场景测试：`./testing/scenarios -race -run '^(TestTsudokuFinalmask|TestTLSOverWebSocket$|TestHTTPConnectionHeader$|TestWireguard$|TestMasque|TestGRPC|TestVless$|TestVlessTls$|TestVlessXtlsVision$|TestVlessXtlsVisionReality$|TestReverseProxy$|TestHTTPConnectMethod$|TestHTTPOutboundServerFirst$)'` 全部通过。
- `go vet`：检查上游涉及包与本仓交集包，仅存在基线既有告警（`transport/internet/splithttp` 与 `proxy/masque/client.go` 的 `XmuxConfig` copylocks、`app/router/command/command.go:128` context cancel 丢弃、`transport/internet/finalmask_tcp_test.go:30` 非测试 goroutine `Fatal`），无新增告警。

### 已确认的验证限制

- `TestTagsCache`、`Test_Dial_DownloadSettingsWithoutAddress`、`TestECHDial*` 与 `TestLive*` 为基线既有或依赖公网的跳过项；`app/router::TestChinaSites` 依赖本机未放置的 `resources/geosite.dat`。
- Linux `-race` 下，`transport/internet/splithttp` 动态证书测试及 `transport/internet/websocket::Test_listenWSAndDial_TLS`、`transport/internet/httpupgrade::Test_listenHTTPUpgradeAndDial_TLS` 均命中 `DEBUG.md` 已记录的 `transport/internet/tls/config.go:256` OCSP 刷新既有数据竞争；三者全包非 `-race` 功能测试及 `testing/scenarios::TestTLSOverWebSocket` 的 `-race` 测试均已通过。
- 未运行依赖 `resources/geoip.dat`/`geosite.dat` 的测试、跨平台编译、根目录 `./xray` 重建或远端生产部署验证。

- [x] 拉取远端与官方 `v26.12.31` 标签，核对 `dac0d69e..b1ed35bd` 增量、冲突预判与全仓移除符号
- [x] 隔离 worktree 无冲突合流 `b1ed35bd`（`v26.12.31`）并核验 3 个交集文件定制完整保留
- [x] 完成版本号、构建、格式、`vprotogen`、`go vet`、上游/本仓 `-race` 与场景测试验证
- [x] 合流提交并快进本地主工作树 `main`
- [x] 修复代码审查检出的 4 项 P1 风险与 1 处死代码并补齐回归单测（`4e639a81`）
- [ ] 推送 `origin/main`（等待用户确认后执行）

## 2026-12-30 跟进上游 `dac0d69e`

- 目标：将官方 `XTLS/Xray-core` `main` 同步到 `dac0d69edc436879022a4ac48f5bbde9d850d127`（相对共同基线 `cfae0322` 新增 5 个提交），保留本仓 Champion、Observatory、XHTTP 流质量观测、HTTP/REALITY/reload 与 `-pidfile` 等全部定制能力。
- 基线：本地 `main` 与 `origin/main` 均为 `2f70f035`；共同基线 `cfae0322`；上游新增 5 个提交、71 个文件（+955/-2551）。
- 上游范围：`common/http2` 修复空闲连接关闭残留与并发流槽位等待阻塞（`bc7ab831` / `#7821`）；`transport/internet/grpc` 客户端切至 `common/http2`、服务端切至 `net/http` 并移除 `grpc-go` 流编码、`transport/internet/grpc/encoding/stream*.{proto,pb.go}`、`transport/internet/tls/grpc.go` 与 `common/buf.NewExisted`，`common/http2` 新增 10 秒 `settingsTimeout`、阻塞上传取消即中断及共享拨号超时不重复重试（`632c549b` / `#7824`）；MASQUE H2 客户端切至 `common/http2` 使帧行为与 `User-Agent` 跟随 TLS 指纹，并忽略 `CONNECT` 2xx 响应的 `Content-Length` 与透传首次建连关闭错误（`06479763` / `#7818`）；修复 `TestIdleRelease` 与 `TestVMessGCMMux` 偶发失败（`c4e825e8` / `#7827`）；`common/session` 以单值 `ContextWithOutbound`/`OutboundFromContext` 替代 `Outbounds` 切片并移除 `Outbound.CanSpliceCopy`，`proxy.Outbound` 新增 `Name()`，`outbound.Handler` 新增 `NewDialContext`，`dialerProxy` 通过克隆 `Inbound` 禁用内层 splice，并简化 Vision/CopyRawConn 签名（`dac0d69e` / `#7830`）。
- 兼容性与部署影响：无 `go.mod`/`go.sum` 依赖变更，无既有自用配置契约破坏。
- 隔离目录：`/tmp/xray-core-upstream-sync-20261230-dac0d69e`（detached worktree，合入后已移除）。
- 冲突预判：`git merge-tree --write-tree` 预测 1 处文本冲突（`testing/mocks/proxy.go`），同时识别出 5 个本仓/定制文件共 12 处旧 `OutboundsFromContext`/`ContextWithOutbounds` 语义适配；实际一致。

### 合流与兼容处理

- 合并提交：`ea2f8d20`，父提交为本地 `2f70f035` 与官方 `dac0d69e`。
- `testing/mocks/proxy.go`：采用上游生成的 `ProxyOutbound.Name()` mock 实现与有序导入。
- `common/session/outbound_signal.go`：`CurrentOutboundTag` 改用 `OutboundFromContext(ctx)`，与 `transport/internet/dialer.go::redirect` 的单值子 context 覆写保持一致，多跳 `dialerProxy` relay 隔离语义不变。
- 本仓定制测试适配：`app/dispatcher/outbound_feedback_test.go`（6 处）、`app/proxyman/outbound/relay_state_test.go`（3 处）、`proxy/http/client_feedback_test.go`（1 处）及 `proxy/vless/multiplex/client_test.go` 的 `TestClientFreshQualityProbeBypassesMultiplex`（1 处）全部迁移至 `session.ContextWithOutbound`。
- 自动合并核对：`app/dispatcher/default.go`、`app/proxyman/outbound/handler.go`、`common/session/context.go`、`common/session/session.go`、`proxy/freedom/freedom.go`、`proxy/freedom/freedom_test.go`、`proxy/http/client.go`、`proxy/vless/inbound/inbound.go`、`proxy/vless/multiplex/client.go`、`proxy/vless/outbound/outbound.go`、`transport/internet/dialer.go` 均保留本仓全部定制逻辑并与上游改动共存。
- 伴随修复提交：`8fa1d683`，在 `app/router/config.go::(*RoutingRule).BuildCondition` 补回早先合流遗漏的 `LocalOs` 匹配分支（`NewLocalOSMatcher(rr.LocalOs)`）。
- 相对新基线 `dac0d69e` 的本地补丁集（更新本记录前）为 116 个文件（+13269/-508）。

### 验证记录

环境：Linux linux/amd64、Go 1.27.5；使用 `-count=1`。

- 构建、格式与生成文件：`go build ./...`、`go test -run '^$' ./...`、`go run ./infra/vformat/main.go -mode check -pwd ./`、`go run ./infra/vprotogen -mode check -pwd ./`、`git diff --cached --check` 及 `go.mod`/`go.sum` 一致性核对全部通过。
- 上游受影响包 `-race`：`./common/http2/... ./common/buf ./common/session ./app/dispatcher ./app/proxyman/inbound`、`./app/proxyman/outbound -skip '^TestTagsCache$'`（含新增 `TestDialerProxySession` 与本仓 `TestOutboundQualityManagerLifecycle`/`TestRelayAware*`）、`./transport/internet/grpc/... ./transport/internet/masque/... ./transport/internet/finalmask/turn`、`./transport/internet -run 'TestPacketConnReadWrite'`、`./proxy ./proxy/dns ./proxy/dokodemo ./proxy/freedom ./proxy/http ./proxy/hysteria/... ./proxy/loopback ./proxy/masque/... ./proxy/shadowsocks ./proxy/shadowsocks_2022 ./proxy/socks ./proxy/trojan ./proxy/tun ./proxy/vless/... ./proxy/vmess/... ./proxy/wireguard` 全部通过。
- 路由与本仓核心定制包 `-race`：`./app/router -skip '^TestChinaSites$'`（含 `TestLocalOSRule`、`TestChampion*`、`TestReloadRules*`、`TestObservatoryOverlay*` 等）、`./app/observatory/... ./app/metrics ./app/router/command ./common/log ./core ./main/... ./infra/conf/... ./transport/internet/reality`、`./transport/internet/splithttp -run 'Test(QUICQuality|StreamQuality|BrowserOfFingerprint)'` 全部通过；`./transport/internet/splithttp -skip '^Test_Dial_DownloadSettingsWithoutAddress$'` 非 `-race` 功能测试全部通过。
- 场景测试：`./testing/scenarios -run '^(TestGRPC|TestGRPCMultiMode|TestMasque|TestDialerProxy$|TestVMessGCMMux$|TestVless$|TestVlessTls$|TestVlessXtlsVision$|TestVlessXtlsVisionReality$|TestReverseProxy$|TestHTTPConnectMethod$|TestHTTPOutboundServerFirst$|TestBlackhole$|TestDokodemoTCP$)'` 全部通过。
- `go vet`：检查上游涉及包与本仓改动包，仅存在基线既有告警（`proxy/vmess/encoding/commands.go` 不可达代码、`proxy/masque/client.go` `XmuxConfig` copylocks），无新增告警。

### 已确认的验证限制

- `TestTagsCache` 与 `Test_Dial_DownloadSettingsWithoutAddress` 为基线既有跳过项；`app/router::TestChinaSites` 依赖本机未放置的 `resources/geosite.dat`。
- `transport/internet/splithttp` 中使用动态 TLS 证书监听的测试（`Test_ListenXHAndDial_QUIC`、`Test_ListenXHAndDial_TLS`、`Test_ListenXHAndDial_H2UpH3Down`、`Test_UplinkHTTPMethodOptions/tls/packet-up`）在 Linux `-race` 下命中 `DEBUG.md` 已记录的 `transport/internet/tls/config.go:256` 证书 OCSP 刷新既有数据竞争，非 `-race` 功能测试均已通过。
- 未运行依赖 `resources/geoip.dat`/`geosite.dat` 的测试、跨平台编译、根目录 `./xray` 重建或远端生产部署验证。

- [x] 拉取远端并核对 `cfae0322..dac0d69e` 增量、冲突预判与 `#7830` 全仓符号核查
- [x] 隔离 worktree 解决 `testing/mocks/proxy.go` 冲突并完成 5 个文件 12 处 `ContextWithOutbound` 适配
- [x] 完成构建、格式、`vprotogen`、`go vet`、上游/本仓 `-race` 与场景测试验证
- [x] 合流提交并快进本地主工作树 `main`
- [x] 补回 `app/router/config.go` 的 `LocalOs` 分支并推送 `origin/main`

## 2026-12-28 跟进上游 `cfae0322`

- 目标：将官方 `XTLS/Xray-core` `main` 同步到 `cfae0322b45a1b31e774499cd3acfdd1a45d5978`（相对共同基线 `cb0b20ee` / `v26.12.22` 新增 10 个提交），保留本仓 Champion、Observatory、XHTTP 流质量观测、HTTP/REALITY/reload 与 `-pidfile` 等全部定制能力。
- 基线：本地 `main` 与 `origin/main` 均为 `478aa8dd`；共同基线 `cb0b20ee`；上游新增 10 个提交、70 个文件（+1646/-974）。
- 上游范围：`common/http2` 新增 Firefox/Safari 拟态并按 TLS 指纹联动选择 H2 拟态、`User-Agent` 与保活周期（`9ace5d9c` / `#7733`）；修复 CLI 参数、`-dump`、`-confdir` 与 YAML 多文档等校验问题（`8b5f7c86` / `#7761`，`go.mod` 将已有的 `gopkg.in/yaml.v2 v2.4.0` 从 indirect 提为 direct）；修复默认本地 DNS 初始化（`12c8adde` / `#7752`）；HTTP 入站显式 URL scheme 仅允许 `http://`（`7041bd62` / `#7788`）；Socks 入站空 `settings.ip` UDP ASSOCIATE 防 panic（`c2a7926c` / `#7775`）；路由规则与 API 新增 `userLevel`，移除 `app/routing` 与 `app/router/session` 接口改用具体类型（`567dbc26` / `#7790`）；Hysteria 删用户同步关闭关联 QUIC 资源（`e57ca61c` / `#7797`）；`TimeoutWrapperReader` 透传 `Interrupt`/`Close`（`efb2a9d7` / `#7787`）；`OriginalDestination()` 忽略等于本地地址的结果并在 `dokodemo` 中仍提取 TLS SNI（`9ee9ed6e` / `#7783`）；XDRIVE S3 删会话失败时兜底清理空方向目录（`cfae0322` / `#7768`）。
- 兼容性与部署影响：无新增外部依赖，无既有自用配置契约破坏。
- 隔离目录：`/tmp/xray-core-upstream-sync-20261228-cfae0322`（detached worktree，合入后已移除）。
- 冲突预判：`git merge-tree --write-tree` 预测 4 处文本冲突：`app/dispatcher/default.go`、`app/router/config.pb.go`、`infra/conf/router_test.go`、`main/run.go`；实际一致。

### 合流与兼容处理

- 合并提交：`a6fa2844`，父提交为本地 `478aa8dd` 与官方 `cfae0322`。
- `app/dispatcher/default.go`：移除 `app/router/session` 导入，改用 `router.ContextFromSession(ctx)` 与 `route.InboundTag`/`route.OutboundTag`/`route.RuleTag`，保留本仓 `ruleTag`、`accessMessage` 延时记录与 `newOutboundDispatchContext`。
- `infra/conf/router_test.go`：同时保留上游新增 `TestRouterConfigUserLevel` 与本仓 4 项 `TestRouterConfigChampionStrategy*` 测试。
- `main/run.go`：接纳上游参数检查、内联 `-dump`、`readConfDir`/`getConfigFilePath` 改进并移除未用导入与 `dumpConfig`，保留本仓 `-pidfile`、`writePIDFile`、`removePIDFile`、`fileExists` 与 `dirExists`。
- `app/router/config.pb.go`：使用 `go run ./infra/vprotogen -pwd ./` 重新生成，同时包含上游 `RoutingRule.user_level_list` 与本仓 `StrategyChampionConfig`；`app/router/command/command.pb.go` 与 `command_grpc.pb.go` 经 `vprotogen -mode check` 校验通过。
- 自动合并核对：`transport/internet/splithttp/dialer.go`、`proxy/http/client.go`、`proxy/http/server.go`、`transport/internet/reality/reality.go`、`app/router/router.go`、`app/router/config.go`、`app/router/command/command.go` 均保留本仓全部定制逻辑并与上游改动共存。
- 相对新基线 `cfae0322` 的本地补丁集（更新本记录前）为 117 个文件（+13230/-509）。

### 验证记录

环境：macOS darwin/arm64、Go 1.27.5；使用 `-count=1`。

- 构建与格式：`go build ./...`、`go test -run '^$' ./...`、`go run ./infra/vformat/main.go -mode check -pwd ./`、`go run ./infra/vprotogen -mode check -pwd ./`、`git diff --cached --check` 全部通过。
- 上游受影响包 `-race`：`./app/dispatcher ./app/router/command ./common/buf ./common/http2/... ./common/log ./common/net ./common/utils ./core ./infra/conf/... ./main/...`、`./app/dns -run 'Test(DoH|Local|Hosts|Fake|New)'`、`./proxy/dokodemo ./proxy/http ./proxy/hysteria/... ./proxy/socks ./proxy/tun ./transport/internet ./transport/internet/finalmask/xdns ./transport/internet/hysteria ./transport/internet/reality`、`./transport/internet/splithttp -skip '^Test_Dial_DownloadSettingsWithoutAddress$'`（含新增 `TestBrowserOfFingerprint` 与本仓 `TestStreamQualityConnALPNNegotiation`）、`./transport/internet/tls -skip '^TestECHDial'`、`./transport/internet/xdrive -skip '^TestLive'` 全部通过。
- 路由与本仓核心定制包 `-race`：`./app/router`（含 `TestUserLevelMatcherRejectsOverflow`、`TestChampion*`、`TestReload*` 等）、`./common/session ./app/observatory/... ./app/metrics ./proxy/freedom ./proxy/vless/... ./proxy/masque/... ./transport/internet/masque/...`、`./app/proxyman/outbound -skip '^TestTagsCache$'` 全部通过。
- 场景测试：`./testing/scenarios -run 'Test(SplitHTTP|XHTTP|Vless|ReverseProxy|HTTP|Blackhole|Freedom|Masque|Socks|Dokodemo|Hysteria)'` 全部通过。
- `go vet`：检查上游涉及包与本仓相关包，仅存在基线既有告警（`app/router/command/command.go:128` context cancel 丢弃、`transport/internet/splithttp` `XmuxConfig` copylocks、`transport/internet/finalmask_tcp_test.go:30` 非测试 goroutine `Fatal`），无新增告警。

### 已确认的验证限制

- `TestTagsCache`、`Test_Dial_DownloadSettingsWithoutAddress`、`TestECHDial*` 与 `TestLive*` 为基线既有或依赖公网的跳过项。
- 未运行依赖 `resources/geoip.dat`/`geosite.dat` 的测试、Linux/Windows 交叉编译或远端生产部署验证。

- [x] 拉取远端并核对 `cb0b20ee..cfae0322` 增量与冲突预判
- [x] 隔离 worktree 解决 4 处冲突并用 `vprotogen` 重新生成 `app/router/config.pb.go`
- [x] 完成构建、格式、`vprotogen`、`go vet`、上游/本仓 `-race` 与场景测试验证
- [x] 合流提交并快进本地主工作树 `main`
- [ ] 推送 `origin/main`（等待用户确认后执行）

## 2026-12-22 跟进上游 `cb0b20ee` / `v26.12.22`

- 目标：将官方 `XTLS/Xray-core` `main` 同步到 `cb0b20ee851d7fd68a903756b0c6ae3cd6486349`（精确标签 `v26.12.22`，相对共同基线 `9729c7bb` 新增 3 个提交），保留本仓全部定制能力。
- 基线：本地 `main` 与 `origin/main` 均为 `fe4ad6a7`；共同基线 `9729c7bb`；上游新增 3 个提交、15 个文件（+2113/-53）。
- 上游范围：XTLS Vision 在 `VisionWriter` 中以 `tlsRecordEnd` 跨多次写入跟踪内部 TLS 记录边界并替代 `IsCompleteRecord`（`3f47266d` / `#7452`）；新增客户端 UDP TURN finalmask（JSON `"type": "turn"`，`d936ae39` / `#7532`），`go.mod`/`go.sum` 新增精确版本依赖 `github.com/pion/turn/v4 v4.1.4` 与间接依赖 `github.com/pion/randutil v0.1.0`；版本提交 `v26.12.22`（`cb0b20ee`）将 `common/version/version.go` 从 `26.11.9` 更新至 `26.12.22`。
- 兼容性与部署影响：无既有配置契约破坏；本仓无其他文件引用 `IsCompleteRecord`，`VisionWriter` 改动与 `app/proxyman/outbound/relay_state.go` 的 `relayAwareWriter` 正交。
- 隔离目录：`/tmp/xray-core-upstream-sync-20261222-cb0b20ee`（detached worktree，合入后已移除）。
- 冲突预判：`git merge-tree --write-tree` 预测 0 处冲突；实际一致。

### 合流与兼容处理

- 合并提交：`ef5f043e`，父提交为本地 `fe4ad6a7` 与官方 `cb0b20ee`（`v26.12.22`），零文本冲突自动合入全部 15 个文件，与本仓 117 个定制文件无文件交集。
- 依赖更新：已按上游清单拉取 `github.com/pion/turn/v4@v4.1.4` 与 `github.com/pion/randutil@v0.1.0`，核对 `go.mod`/`go.sum` 无额外未暂存改动。
- 生成文件核对：`git diff --cached --name-only -- '*.proto' '*.pb.go'` 仅包含上游新增的 `transport/internet/finalmask/turn/config.proto` 与 `transport/internet/finalmask/turn/config.pb.go`，且 `git diff cb0b20ee -- transport/internet/finalmask/turn/` 为空。
- 相对新基线 `cb0b20ee` 的本地补丁集（更新本记录前）为 117 个文件（+13191/-508）。

### 验证记录

环境：macOS darwin/arm64、Go 1.27.5；使用 `-count=1`。

- 构建与格式：`go build ./...`、`go test -run '^$' ./...`、`go run ./infra/vformat/main.go -mode check -pwd ./`、`git diff --cached --check` 全部通过。
- 版本号核验：`go run ./main version` 输出 `Xray 26.12.22 (Xray, Penetrates Everything.) Custom (go1.27.5 darwin/arm64)`，全仓无遗留 `26.11.9` 代码引用；本地已拉取官方 `v26.12.22` tag（指向 `cb0b20ee`），未改写其指向，`origin` 当前无任何 tag。
- 上游受影响包 `-race` 与 `go vet`：`./proxy`（含 `TestVisionWriterSwitchesOnBackToBackRecords`、`TestTlsRecordEnd`）、`./proxy/vless/...`、`./transport/internet/finalmask/turn`（10 项单元测试）、`./infra/conf`、`./common/version` 的 `-race` 测试与 `go vet` 全部零告警通过。
- 本仓核心定制包 `-race`：`./common/session ./common/log ./app/dispatcher ./app/observatory/... ./app/metrics ./main ./app/router/command ./proxy/http ./proxy/freedom ./proxy/masque/... ./transport/internet/masque/...`、`./app/proxyman/outbound -skip '^TestTagsCache$'`、`./app/router -run 'Test(Champion|Reload|ObservatoryOverlay|Balancer)'`、`./transport/internet/splithttp -skip '^Test_Dial_DownloadSettingsWithoutAddress$'` 全部通过。
- 场景测试：`./testing/scenarios -run 'Test(Vless|SplitHTTP|XHTTP|ReverseProxy|HTTP|Blackhole|Freedom|Masque)'` 全部通过。

### 已确认的验证限制

- 本机未安装 `protoc`，未运行 `infra/vprotogen -mode check`；已核对 `transport/internet/finalmask/turn/config.proto` 与 `config.pb.go` 同上游 `cb0b20ee` 完全一致，本轮无本仓 `.proto`/`.pb.go` 变更。
- `TestTagsCache`（`app/proxyman/outbound`）与 `Test_Dial_DownloadSettingsWithoutAddress`（`transport/internet/splithttp`）为基线既有跳过项。
- 未运行依赖 `resources/geoip.dat`/`geosite.dat` 的测试、Linux/Windows 交叉编译、真实外部 TURN 服务器连通性验证或远端生产部署验证。

- [x] 拉取远端并核对 `9729c7bb..cb0b20ee`（`v26.12.22`）增量与冲突预判
- [x] 隔离 worktree 无冲突合流 `cb0b20ee` 并核对 `turn` 依赖与生成文件
- [x] 完成构建、格式、`go vet`、上游/本仓 `-race` 与场景测试验证
- [x] 合流提交并快进本地主工作树 `main`
- [ ] 推送 `origin/main`（等待用户确认后执行）

## 2026-12-22 跟进上游 `9729c7bb`

- 目标：将官方 `XTLS/Xray-core` `main` 同步到 `9729c7bba631fe55fb2a0ffe9db135d14de64f98`（相对共同基线 `f964526e` 新增 5 个提交），重点核验 `#7674`（`common/http2` Chromium 拟态）与本仓 `proxy/http/client.go`、`transport/internet/reality/reality.go`、`transport/internet/splithttp/dialer.go` 及 `tlsStreamQualityConn` 的兼容。
- 基线：本地 `main` 与 `origin/main` 均为 `51bb233e`；共同基线 `f964526e`；上游新增 5 个提交、29 个文件（+1245/-86）。
- 上游范围：`common/http2` 新增 Chromium 拟态并默认启用到 XHTTP/2、HTTP 出站 h2、REALITY 爬虫、DoH DNS、geodata 下载、TLS ECH、XDNS DoH 与 XDRIVE（`0d9a2f51` / `#7674`）；Windows `ListenSystemUDP` 忽略 `WSAEMSGSIZE` 超大 UDP 报错误（`a9f182b3` / `#7721`）；`header-custom` finalmask 丢弃超长 UDP 包且读取不越界（`0e7cdd03` / `#7723`）；更新 Chrome/Firefox 双周版本推算并修复 Edge UA 空格（`d92b9efd` / `#7725`）；mKCP 跳过空数据分片防 panic（`9729c7bb` / `#7727`）。
- 兼容性与部署影响：无外部配置契约或 `.proto` 变更；HTTP/2 出站、XHTTP/2 与 DoH 等默认切换为 Chromium 帧/窗口/header 行为，无需修改部署配置。
- 隔离目录：`/tmp/xray-core-upstream-sync-20261222-9729c7bb`（detached worktree，合入后已移除）。
- 冲突预判：`git merge-tree --write-tree` 预测 0 处冲突；实际一致。

### 合流与兼容处理

- 合并提交：`66ef6e7d`，父提交为本地 `51bb233e` 与官方 `9729c7bb`，无冲突自动合入全部 29 个文件。
- `transport/internet/splithttp/dialer.go`：自动合入 `Browser: http2.Chromium` 到 `createHTTPClient` 的 `http2.ClientConfig`；本仓常规 XMux 与 `IsFreshQualityProbe` 共用该函数，两端同步启用 Chromium 拟态，且 `tlsStreamQualityConn` 透传 `ConnectionState()` 继续通过 `TestStreamQualityConnALPNNegotiation`。
- `proxy/http/client.go`：自动切换至 `common/http2` 并为 h2 CONNECT 隧道启用 `Browser: http2.Chromium`、`DisableCompression: true`、`IdleConnTimeout: net.ConnIdleTimeout`；保留本仓 `httpConnectStatusError`、`MarkOutboundTargetOrCapabilityError` 与 `cachedH2` 复用逻辑。
- `transport/internet/reality/reality.go`：自动切换 REALITY 爬虫到 `common/http2` 并启用 `Browser: http2.Chromium`；保留本仓 ML-DSA 公钥缓存、`getPathLocked` 空映射保护与 `randRange`。
- 相对新基线 `9729c7bb` 的本地补丁集（更新本记录前）为 117 个文件（+13152/-508）。

### 验证记录

环境：macOS darwin/arm64、Go 1.27.5；使用 `-count=1`。

- 构建与格式：`go build ./...`、`go test -run '^$' ./...`、`GOOS=windows GOARCH=amd64 go build ./transport/internet`、`go run ./infra/vformat/main.go -mode check -pwd ./`、`git diff --cached --check` 通过；核对无 `.proto` / `.pb.go` 变更。
- 上游受影响包 `-race`：`./common/http2/...`、`./common/utils`、`./proxy/http`（含新增 `TestH2TunnelChromium` 与本仓 feedback 用例）、`./app/dns -run 'TestDoH'`、`./app/geodata`、`./transport/internet/finalmask/header/custom`、`./transport/internet/finalmask/xdns`、`./transport/internet/kcp`、`./transport/internet/reality`、`./transport/internet/tls -skip '^TestECHDial'`（含新增 `TestECHDNSQueryChromium`）、`./transport/internet/splithttp -skip '^Test_Dial_DownloadSettingsWithoutAddress$'`、`./transport/internet/xdrive -skip '^TestLive'` 全部通过。
- 本仓核心定制包 `-race`：`./common/session ./common/log ./app/dispatcher ./app/observatory/... ./app/metrics ./main ./app/router/command ./proxy/freedom ./proxy/vless/... ./proxy/masque/... ./transport/internet/masque/... ./infra/conf`、`./app/proxyman/outbound -skip '^TestTagsCache$'`、`./app/router -run 'Test(Champion|Reload|ObservatoryOverlay|Balancer)'` 全部通过。
- 场景测试：`./testing/scenarios -run 'Test(SplitHTTP|XHTTP|Vless|ReverseProxy|HTTP|Blackhole|Freedom|Masque|KCP|MKCP)'` 全部通过。
- `go vet`：检查全部 13 个上游改动相关包，仅存在基线既有的 `transport/internet/splithttp` `XmuxConfig` copylocks 与 `transport/internet/finalmask_tcp_test.go:30` 非测试 goroutine `Fatal` 告警，无新增告警。

### 已确认的验证限制

- 本机未安装 `protoc`，未运行 `infra/vprotogen -mode check`（本轮无 proto 改动）。
- `TestTagsCache`、`Test_Dial_DownloadSettingsWithoutAddress`、`TestECHDial*` 与 `TestLive*` 为基线既有或依赖公网的跳过项。
- Windows UDP `WSAEMSGSIZE` 仅验证了 `GOOS=windows GOARCH=amd64 go build ./transport/internet` 编译，未在真实 Windows 宿主机运行；未运行依赖 `resources/geoip.dat`/`geosite.dat` 的测试、完整跨平台编译或远端部署。

- [x] 拉取远端并核对 `f964526e..9729c7bb` 增量与冲突预判
- [x] 隔离 worktree 合流 `9729c7bb` 并复核 `splithttp`/`proxy/http`/`reality` 自动合并语义
- [x] 完成构建、Windows 编译检查、格式、上游/本仓 `-race`、场景与 `go vet` 验证
- [x] 合流提交并快进本地主工作树 `main`
- [ ] 推送 `origin/main`（等待用户确认后执行）

## 2026-12-22 跟进上游 `f964526e`

- 目标：将官方 `XTLS/Xray-core` `main` 同步到 `f964526e75`（`f964526e`，相对共同基线 `900fb489` 新增 3 个提交），重点核验 MASQUE 出站重试提交 `#7705` 与本仓 Observatory、Champion、access log、BBR 及 XMux 定制逻辑的兼容，并保留本仓全部定制能力。
- 基线：本地 `main` 与 `origin/main` 均为 `c28dba05`；共同基线 `900fb489`；上游新增 3 个提交、5 个文件（+157/-8）。
- 上游范围：TUN 入站丢弃发往组播与受限广播地址（`255.255.255.255`）的数据包（`0a6b25fb` / `#7618`）；MASQUE 出站 `Client.establish()` 使用 `retry.ExponentialBackoff(5, 100)` 重试瞬时拨号与握手错误并在上下文取消时停止（`765ab5aa` / `#7705`）；XDNS finalmask DoH 解析器随生命周期关闭底层 h2 连接并修复 `dialCtx` 变量遮蔽（`f964526e` / `#7717`）。
- 兼容性与部署影响：无外部配置契约或 protobuf 变更；MASQUE（含 WARP over H2 443 端口）遇到偶发 `publicKey` 不匹配等瞬时握手错误时会在 `establish()` 内退避重试，降低客户端连接中断与 Observatory 误报下线概率。
- 隔离目录：`/tmp/xray-core-upstream-sync-20261222-f964526e`（detached worktree，合入后已移除）。
- 冲突预判：`git merge-tree --write-tree` 预测 0 处冲突；实际一致。

### 合流与兼容处理

- 合并提交：`631ca11c`，父提交为本地 `c28dba05` 与官方 `f964526e`，无冲突自动合入全部 5 个上游变更文件。
- MASQUE `#7705` 兼容审查：
  - `Client.establish()` 最多重试 5 次（退避 0/100/200/300/400 ms，受 `establishTimeout = 10s` 与 `c.ctx` 约束），取消时立刻退出；全部失败时仍写入 `c.lastErr` / `c.lastErrAt`（`retryInterval = 1s`）并优先复用 XMux 现有健康隧道。
  - 与本仓 Observatory / Champion 兼容：TCP 拨号成功触发的 `OutboundSignalDialSuccess` 不清零失败 streak 也不拉活死节点；瞬时握手失败在 `establish()` 内部吸收，避免误报 `pre_relay_proxy_failure`；5 次全部失败时单次请求仍只上报一次失败信号。MASQUE 不上报被动传输质量，不触发 `IsFreshQualityProbe`。
  - 与本仓 `transport/internet/hysteria/congestion/bbr` 的 `bytesInFlight` 修复、`transport/internet/splithttp/mux.go` 及 `transport/internet/tls` `allowInsecure` 均保持兼容。
- 伴随修复提交：`4e870826`（`common/log/access.go`、`common/log/access_test.go`）：`RecordAccessMessageFromContextWithEgress` 改为先调用 `MarkLogged()` 抢占记录权再调用 `SetEgressFromAddr(addr)` 与 `Record(accessMessage)`，消除 MASQUE `#7705` 等拨号重试路径在 TCP 建连成功、TLS 握手失败并重试时与异步 `generalLogger.run()` 并发读写 `AccessMessage.Egress` 的数据竞争；补充 `-race` 回归测试 `TestRecordAccessMessageFromContextWithEgressDoesNotMutateAfterLogged`。
- 相对新基线 `f964526e` 的本地补丁集（更新本记录前）为 117 个文件（+13109/-508）。

### 验证记录

环境：macOS darwin/arm64、Go 1.27.5；使用 `-count=1`。

- `go build ./...` 与 `go test -run '^$' ./...`（全仓测试包编译）通过。
- 格式与空白：`gofmt`、`go run ./infra/vformat/main.go -mode check -pwd ./`、`git diff --check` 通过；核对 `git diff HEAD -- '*.proto' '*.pb.go'` 为空。
- 上游受影响包与 MASQUE `-race`：`./proxy/masque/...`（16 项，含 `#7705` 新增 `TestEstablishRetriesTransientDialErrors` 与 `TestEstablishStopsOnCancel`）、`./transport/internet/masque/...`（含 WARP H3/H2/校验用例）、`./proxy/tun`（含 `#7618` 新增 `TestNoSessionsForMulticastOrBroadcast`）、`./transport/internet/finalmask/xdns`、`./common/log`（含新增 `TestRecordAccessMessageFromContextWithEgressDoesNotMutateAfterLogged`）、`./transport/internet/hysteria/congestion/bbr` 全部通过。
- 本仓核心定制包 `-race`：`./common/session ./app/dispatcher ./app/observatory/... ./app/metrics ./main ./app/router/command ./proxy/http ./proxy/freedom ./proxy/vless/... ./infra/conf`、`./app/proxyman/outbound -skip '^TestTagsCache$'`、`./app/router -run 'Test(Champion|Reload|ObservatoryOverlay|Balancer)'`、`./transport/internet/splithttp -skip '^Test_Dial_DownloadSettingsWithoutAddress$'` 全部通过。
- 场景测试：`./testing/scenarios -race -run '(?i)masque'`（6 项：`TestMasque`、`TestMasqueHTTP2`、`TestMasqueServer`、`TestMasqueServerHTTP2`、`TestMasqueServerRejectsWrongPassword`、`TestMasqueServerClientToClient`）与 `./testing/scenarios -run 'Test(SplitHTTP|XHTTP|Vless|ReverseProxy|HTTP|Blackhole|Freedom)'` 全部通过。
- `go vet`：检查 `./proxy/masque/... ./transport/internet/masque/... ./proxy/tun ./transport/internet/finalmask/xdns ./common/log`，仅存在上游基线既有的 `proxy/masque/client.go:102` `XmuxConfig` copylocks 告警，无本次新增告警。

### 已确认的验证限制

- 本机未安装 `protoc`，未运行 `infra/vprotogen -mode check`；已核对本轮无 `.proto` 或 `.pb.go` 变更。
- `TestTagsCache`（`app/proxyman/outbound`）与 `Test_Dial_DownloadSettingsWithoutAddress`（`transport/internet/splithttp`）为基线既有跳过项。
- 未运行依赖 `resources/geoip.dat` / `geosite.dat` 的用例，也未运行 Linux/Windows 交叉编译、真实 Cloudflare WARP 端点连通性或远端生产部署验证。

- [x] 拉取远端并核对 `900fb489..f964526e` 增量与冲突预判
- [x] 隔离 worktree 合流 `f964526e` 并审查 MASQUE `#7705` 与本仓交互
- [x] 修复 `common/log/access.go` 拨号重试下的 `Egress` 并发竞态并补测
- [x] 完成构建、格式、MASQUE/上游/本仓 `-race`、场景与 `go vet` 验证
- [x] 合流提交并快进本地主工作树 `main`
- [ ] 推送 `origin/main`（等待用户确认后执行）

## 2026-12-21 跟进上游 `900fb489`

- 目标：配置只读 `upstream` 远端并将官方 `XTLS/Xray-core` `main` 同步到 `900fb489636b89cb83a7f95c2793b08757f2b0bb`（相对共同基线 `88227214` 新增 7 个提交），保留本地 Champion、Observatory 主动探测与被动传输质量采集、XHTTP 双栈单入站、REALITY ML-DSA 公钥缓存、TLS `allowInsecure`、SplitHTTP XMux 默认、公网明文出站与本地健康检查 HTTP 204 语义。
- 基线：本地 `main` 与 `origin/main` 均为 `0ad21630`；共同基线 `88227214`；上游新增 7 个提交、44 个文件（+9244/-167）。
- 上游范围：uTLS 与 REALITY 禁用 `DynamicRecordSizing`、施加 Chrome 30s 握手超时并无条件抑制 uTLS `close_notify`（#7661）；新增 `common/http2` 客户端库并为 XHTTP/2 客户端支持 `h2Params` 与 `ALPNTransport` 动态协议协商（#7613）；TUN inbound 新增可选 `SetFlowAdmission` 回调（#7528）；VLESS Encryption 客户端 0-RTT 票据过期改用墙钟时间（#7692）；XDNS finalmask 实现 `SetReadDeadline` 以解除 QUIC 关闭阻塞（#7665）；UDP inboundWorker 将 `udpSessionPipeBufferSize` 升至 64 KiB（#7676）；Shadowsocks AEAD 编码 UDP 包前校验缓冲区长度以防 panic（#7600）。
- 兼容性与部署影响：无外部配置契约破坏。
- 隔离目录：`/tmp/xray-core-upstream-sync-20261221-900fb489`（detached worktree，合入后已移除）。
- 冲突预判：`git merge-tree --write-tree` 预测 2 处文本冲突：`transport/internet/splithttp/dialer.go`、`transport/internet/splithttp/hub.go`；实际一致。

### 合流与兼容处理

- 合并提交：`21e2f31b`，父提交为本地 `0ad21630` 与官方 `900fb489`。
- `transport/internet/splithttp/quality.go`：新增 `tlsStreamQualityConn`，当底层连接实现 `ConnectionState() crypto/tls.ConnectionState` 时透传 TLS 状态，避免 `common/http2.ALPNTransport` 对流质量包装连接断言失败并导致 TLS XHTTP 出站拨号报错；明文 TCP 与 `*reality.UConn` 维持原 `*streamQualityConn` 类型特征不变。
- `transport/internet/splithttp/dialer.go`：接纳上游 `common/http2`、`ALPNTransport`、`decideHTTPVersion` 返回 `"auto"` 与 TLS 10s 握手超时；提取 `parseH2Config` 供 `IsFreshQualityProbe` 与常规 XMux 共享，确保主动探测与常规连接使用同一份 `h2Params`；保留 `dialStreamWithQuality`、`beginQUICQuality`、`DownloadSettings` 非空校验与 `WaitReadCloser.Fail` 透传；对 `reality.UClient` 失败时仅在非 `"REALITY: processed invalid connection"` 错误关闭底层连接，保护后台爬虫连接。
- `transport/internet/splithttp/hub.go` 与 `listen.go`：保留双栈 `ListenXH` 结构并改为调用上游 `l.config.parseH2Params()`；在 `listen.go` 补齐上轮 `#7582` 拆分遗漏的 `internet.NewOnceCloseListener(l.listener)` 与 `ReceiveOriginalDestAddress` 下的 `internet.CaptureOriginalDestination`。
- `transport/internet/splithttp/quality_test.go`：适配 `createHTTPClient` 四参数签名，并新增不按 `arm64` 跳过的 `TestStreamQualityConnALPNNegotiation`（覆盖 `h2/stdlib`、`h2/chrome`、`http11/stdlib` 的常规拨号与 `FreshQualityProbe` 往返及生命周期事件）。
- 自动合并：`transport/internet/reality/reality.go` 同时保留本地 ML-DSA 公钥缓存、`getPathLocked` 空映射保护、`randRange` 与上游 `DynamicRecordSizingDisabled`/30s 握手超时；`transport/internet/splithttp/client.go` 同时保留 `WaitReadCloser.Fail` 与上游 `ALPNTransport.HTTP1Dialer`。
- 相对新基线 `900fb489` 的本地补丁集为 117 个文件（+13033/-508）。

### 验证记录

环境：macOS darwin/arm64、Go 1.27.5；使用 `-count=1`。

- `go build ./...` 与 `go test -run '^$' ./...`（全部测试包编译）通过。
- 格式与空白：`gofmt`、`go run ./infra/vformat/main.go -mode check -pwd ./`、`git diff --check` 通过。
- 上游受影响包：`./app/dns -run 'TestDoH'`、`./app/geodata ./app/proxyman/inbound ./proxy/shadowsocks ./proxy/tun ./proxy/vless/encryption/... ./transport/internet/finalmask/xdns ./transport/internet/grpc/... ./transport/internet/reality`、`./transport/internet/tls -skip '^TestECH'` 通过；`./transport/internet/splithttp -race -skip '^Test_Dial_DownloadSettingsWithoutAddress$'`（含新增 `TestStreamQualityConnALPNNegotiation` 3 个子用例与 `TestQUICQuality*`）通过。
- 本地定制包 `-race`：`./common/session ./common/log ./proxy/http ./proxy/freedom ./proxy/vless/... ./app/dispatcher ./app/observatory/... ./app/metrics ./main ./app/router/command`、`./app/proxyman/outbound -skip '^TestTagsCache$'`、`./app/router` Champion/Reload/ObservatoryOverlay/策略聚焦用例通过。
- 场景测试：`./testing/scenarios -run 'Test(SplitHTTP|XHTTP|Vless|ReverseProxy|HTTP|Blackhole|Freedom)'` 通过。
- `go vet`：检查 `./transport/internet/splithttp ./transport/internet/reality ./transport/internet/tls ./proxy/shadowsocks ./proxy/tun ./proxy/vless/encryption/... ./transport/internet/finalmask/xdns ./common/http2/...`，仅存在上游既有的 `transport/internet/splithttp` `XmuxConfig` copylocks 告警，无本次新增告警。

### 已确认的验证限制

- 本机未安装 `protoc`，未运行 `infra/vprotogen -mode check`；已核对 `git diff HEAD -- '*.proto' '*.pb.go'` 为空，本轮无 proto 或生成文件变更。
- `transport/internet/splithttp` 的 `Test_Dial_DownloadSettingsWithoutAddress` 为基线既有失败用例，本轮跳过；`splithttp_test.go` 既有 TLS 测试在 `arm64` 下跳过，已由不跳过 `arm64` 的 `TestStreamQualityConnALPNNegotiation` 覆盖 TLS ALPN 协商与质量包装路径。
- 本机无 `resources/geoip.dat` 与 `resources/geosite.dat`，未运行依赖该资产的用例，也未运行 Linux/Windows 交叉编译、真实 TUN 设备或远端生产部署验证。

- [x] 配置只读 `upstream` 远端并核对分叉与冲突
- [x] 隔离 worktree 合流 `900fb489` 并完成 `splithttp` 冲突与功能适配
- [x] 完成构建、格式、上游/本地包 `-race`、场景与 `go vet` 验证
- [x] 合流提交并快进本地主工作树 `main`
- [ ] 推送 `origin/main`（等待用户确认后执行）

## 2026-12-09 跟进上游 `61fc41d2`

- 目标：将官方 `XTLS/Xray-core` `main` 同步到 `61fc41d27e4ec44d742e16100791be4884024f11`（`v26.11.9` 之后 8 个提交），保留本地 Champion、observatory 质量反馈、relay 反馈边界、reload、HTTP CONNECT 复用、TLS `allowInsecure`、SplitHTTP XMux 默认、公网明文出站、VLESS reverse 用户 forward 能力与本地健康检查 HTTP 204 语义。
- 基线：本地 `main` 与 `origin/main` 均为 `c0d6471c`；共同基线 `a352b780`；合流前本地独有 72 个提交、上游独有 8 个提交。
- 上游范围：88 个文件（+1217/-2001）。主要变更：对已移除的 legacy nested `vnext` / `servers` 出站写法返回明确错误（#7599）；修复 `Address` 为空等配置 panic（#7564）；移除用户或 inbound 后关闭对应连接，validator 改用 TypedSyncMap 并在删用户时取消上下文（#7545）；XHTTP 服务端拒绝活跃会话上的重复 GET（#7579）；WebSocket 客户端 `delayDialConn` 修复延迟拨号与竞态（#7535）；Hysteria 修复 uint8 分片计数截断 panic（#7591）；`ActivityTimer.SetTimeout` 丢弃过期活动（#7519）；DNS nameserver 与 WireGuard 服务端修复；场景测试并行化并引入 gotestsum 工具依赖（#7594）。
- 兼容性与部署影响：本轮没有新的配置 breaking change。出站仍只接受 flat 写法，但旧 nested 写法现在得到明确错误；`Address` 为空改为按 AnyIP 构建并消除 panic。部署机无需改配置，也未做部署验证。
- 隔离目录：`/tmp/xray-core-upstream-sync-20261209-61fc41d2`；同步分支：`sync/upstream-20261209-61fc41d2`；主工作树只有未跟踪 `.codegraph/`、`.pi/`，保持原样。
- 冲突预判：`git merge-tree --write-tree` 预测 2 处冲突：`infra/conf/xray.go`、`proxy/vless/inbound/inbound.go`；实际一致。

### 合流与兼容处理

- 合并提交：`eb1874d0`，父提交为本地 `c0d6471c` 与官方 `61fc41d2`。
- `infra/conf/xray.go`：保留本地删除 `requiresTransportSecurity` / `validateOutboundTransportSecurity` 及调用点，继续允许 VLESS/Trojan 公网明文出站；上游把参数改成 `*Address` 的两行修改不保留。
- `proxy/vless/inbound/inbound.go`：接受上游 `ContextWithParents(ctx, account.Ctx)` 与 `defer cancel()`，用于移除用户时关闭连接；继续删除 reverse 用户禁止 forward 的检查（既定语义）。
- 自动合并：`proxy/freedom/freedom.go` 同时保留本地 `health` HTTP 204 响应与上游 `TypedSyncMap` 指针改法；`infra/conf/transport_method.go` 同时保留上游 `scMaxEachPostBytes` 校验与本地 SplitHTTP XMux 默认值。
- 相对新基线的本地补丁集为 104 个文件（+11475/-392），文件数与上一轮相同。

### 验证记录

环境：Linux amd64、Go 1.27.3；使用 `GOTOOLCHAIN=local`、`-mod=readonly`、`-count=1`。

- `go build ./...` 与 `go test -run '^$' ./...`（全部测试包编译）通过。
- 格式与生成：`gofmt -l` 无输出；`infra/vformat -mode check`、`infra/vprotogen -mode check` 通过。
- 上游受影响包：`./app/dns ./app/proxyman/inbound ./common/ctx ./common/protocol ./common/signal ./common/utils ./core ./infra/conf ./proxy/freedom ./proxy/hysteria/... ./proxy/masque ./proxy/shadowsocks ./proxy/shadowsocks_2022 ./proxy/trojan ./proxy/vless/... ./proxy/vmess/... ./proxy/wireguard ./testing/servers/udp ./transport/internet/kcp ./transport/internet/splithttp ./transport/internet/tls ./transport/internet/websocket ./transport/internet/xdrive` 通过（ECH/Live/Cloudflare 外部用例按基线跳过）。
- 本地定制包：`./app/dispatcher ./app/observatory/... ./app/metrics ./app/router/... ./proxy/vless/... ./proxy/vmess/... ./proxy/freedom ./app/proxyman/outbound ./common/log ./main ./transport/internet/tls` 通过，`./app/router` 仍有一个基线失败用例（见下方限制）。
- 场景测试：`./testing/scenarios` 82 个用例全量通过（7.6s，上游并行化后耗时从约 258s 降到此值）。
- race：`./app/router` 的 Champion 聚焦用例、`./app/observatory/... ./app/metrics ./app/dispatcher ./proxy/vless/... ./common/log`、`./app/proxyman/outbound -skip '^TestTagsCache$'` 通过。
- 交叉编译：`CGO_ENABLED=0` 下 windows/amd64、windows/arm64、darwin/arm64、linux/arm64、linux/386、freebsd/amd64、openbsd/amd64 的 `go build ./...` 通过。

### 已确认的验证限制

- `resources/geoip.dat`、`resources/geosite.dat` 不在仓库内。本轮从 `Loyalsoldier/v2ray-rules-dat` releases 下载到隔离 worktree 后，`TestDNSScriptGeoIPFallback` 与 geodata 相关用例通过；缺文件时该用例在基线同样失败。
- `./app/router` 的 `TestRouterScriptBalancerReload` 在基线 `c0d6471c` 同样 panic（`core.MustFromContext` 报 `X is not in context`），不是本轮回归。
- `TestTagsCache` 在 race 下的数据竞争属上游既有问题，本轮跳过。
- `go vet` 仅剩基线既有告警：`proxy/vmess/encoding/commands.go` 的 unreachable code，`transport/internet/splithttp`、`transport/internet/xdrive`、`proxy/masque` 的 copylocks，以及 `transport/internet/finalmask/tcp_test.go:30` 的非测试 goroutine 调用；本轮未修改。
- 未编译 android/arm64，未运行真实 TUN/WFP、Windows/macOS 运行验证与生产部署。

- [x] 刷新上游，核对分叉与冲突
- [x] 隔离 worktree 合流并解决 2 处冲突
- [x] 完成构建、上游/本地包、场景、race 与交叉编译验证
- [x] 合流提交并快进主工作树
- [x] 推送 `origin/main` 并核验远端
- 推送结果：合流提交 `eb1874d0` 已普通推送，`git ls-remote origin refs/heads/main` 与本地一致；本记录提交随后推送并核验。

## 2026-12-08 跟进上游 `a352b780`

- 目标：将官方 `XTLS/Xray-core` `main` 同步到 `a352b7807651abd31eb14f02306c0b2a1314d010`（`v26.11.9` 之后再 10 个提交），保留本地 Champion、observatory 质量反馈、relay 反馈边界、reload、HTTP CONNECT 复用、TLS `allowInsecure`、SplitHTTP XMux 默认、公网明文出站、VLESS reverse 用户 forward 能力与本地健康检查 HTTP 204 语义。
- 基线：本地 `main` 与 `origin/main` 均为 `c56b106c`；共同基线 `4d0bfb4d`；合流前本地独有 63 个提交、上游独有 10 个提交。
- 上游范围：54 个文件（+4347/-1119）。主要变更：XMC finalmask 改为 Vanilla 26.3 登录版本表、20 Hz 数据整形并修复两处加密问题（breaking）；所有代理出站移除 legacy nested 配置格式（`vnext`/`servers`）；HTTPUpgrade 修复数据丢失；Linux `process` 规则改用 netlink；uTLS 在外部 ALPN 仅 `http/1.1` 时裁剪 ALPS；TLS `curvePreferences` 改为动态映射；TLS Client Hello 不完整时返回 `ErrProtoNeedMoreData`；XDNS finalmask 服务端校验分片上传长度；依赖升级 miekg/dns 1.1.74、blake3 1.5.3。
- 兼容性与部署影响：出站配置只接受 flat 写法，`settings.vnext`、`settings.servers` 不再解析。目标机实际仍使用 nested `vnext`，新二进制首次启动失败，已改写（见下方部署跟进）。XMC 旧配置需按 26.3 版本表重配。
- 隔离目录：`/tmp/xray-core-upstream-sync-20261208-a352b780`；同步分支：`sync/upstream-20261208-a352b780`；主工作树只有未跟踪 `.codegraph/`、`.pi/`，保持原样。
- 冲突预判：`git merge-tree --write-tree` 预测 2 处冲突：`infra/conf/vless.go`、`infra/conf/xray.go`；实际一致。

### 合流与兼容处理

- 合并提交：`006b0688`，父提交为本地 `c56b106c` 与官方 `a352b780`。
- `infra/conf/vless.go`：采用上游重写的 `Build()`；本地此前为 `validateOutboundTransportSecurity` 保存 `Encryption`、`Address` 的三行改动随 nested 分支一起消失，不再需要。
- `infra/conf/xray.go`：保留本地删除 `validateOutboundTransportSecurity` 与其调用点，继续允许 VLESS/Trojan 公网明文出站；上游对该函数的单行修改不保留。
- `infra/conf/xray_test.go`：`TestOutboundWithoutTransportSecurity` 删除 `vnext`、`servers` 用例，保留 flat 格式，验证明文出站仍能构建且不强制传输加密。
- 其余交集文件 `transport/internet/tls/config.go`、`infra/conf/transport_test.go` 自动合并，本地 `allowInsecure` 语义与测试保留。
- 相对新基线的本地补丁集为 104 个文件（+11380/-392），比上一轮少 `infra/conf/vless.go`（已与上游一致）。

### 验证记录

环境：Linux amd64、Go 1.27.3；使用 `GOTOOLCHAIN=local`、`-mod=readonly`、`-count=1`。

- `go build ./...` 与 `go test -run '^$' ./...`（全部测试包编译）通过。
- 格式与生成：`gofmt -l` 无输出；`infra/vformat -mode check`、`infra/vprotogen -mode check` 通过。
- 上游受影响包：`./common/net/... ./common/protocol/... ./common/reflect ./infra/conf ./main/commands/all/tls ./transport/internet/...` 通过；`./transport/internet/tls` 的 `TestECHDial` 依赖外部 Cloudflare ECH，跳过该用例后通过。
- 本地定制包：`./app/dispatcher ./app/observatory/... ./app/metrics ./app/router/... ./proxy/vless/... ./proxy/vmess/... ./proxy/freedom ./app/proxyman/outbound ./common/log` 通过（`./app/router` 跳过 5 个基线失败用例）。
- 场景测试：`./testing/scenarios` 全量通过（258.8s）。
- race：`./app/router` 的 Champion 聚焦用例、`./app/observatory/... ./app/metrics ./app/dispatcher ./proxy/vless/... ./common/log`、`./app/proxyman/outbound -skip '^TestTagsCache$'` 通过。
- 交叉编译：`CGO_ENABLED=0` 下 windows/amd64、windows/arm64、darwin/arm64、linux/arm64、linux/386、freebsd/amd64、openbsd/amd64 的 `go build ./...` 通过。

### 已确认的验证限制

- `./app/router` 仍有 5 个基线既有失败用例：`TestChinaSites`（缺 `resources/geosite.dat`）、`TestLocalOSRule`、`TestRouterScriptBalancerReload`、`TestRouterScriptConcurrentBalancerReload`、`TestSimpleBalancer`；本轮未修改。
- `go vet ./transport/internet/finalmask` 报 `tcp_test.go:30: call to (*testing.T).Fatal from a non-test goroutine`，在 `c56b106c` 基线复现，属上游既有。
- 未核对目标机部署配置，未编译 android/arm64，未运行真实 TUN/WFP、Windows/macOS 运行验证与生产部署。

- [x] 刷新上游，核对分叉与冲突
- [x] 隔离 worktree 合流并解决 2 处冲突
- [x] 调整 legacy nested 格式相关本地测试
- [x] 完成构建、上游/本地包、场景、race 与交叉编译验证
- [x] 合流提交并快进主工作树
- [x] 推送 `origin/main` 并核验远端
- 推送结果：合流提交 `006b0688` 已普通推送，`git ls-remote origin refs/heads/main` 与本地一致；本记录提交随后推送并核验。

### 部署跟进

- 目标机 `root@172.16.0.1`（主机名 `CIC`）在 18:00 换上 `9219cbb-dirty` 后启动失败：6 个出站仍使用 nested `vnext`（`31_outbound_rndc02_tail`、`32_outbound_bestvm_tail`、`33_outbound_alicehk`、`35_outbound_comet_chi_tail`、`36_outbound_aws_jp_tail`、`37_outbound_aws_hk_tail`），报 `VLESS: "address" is not set`。
- 处理：先在 `/tmp/xray-confd-test` 改写并用 `xray run -test` 验证，再备份原目录到 `/etc/xray/conf.d.bak-20261208-1820`，覆盖 6 个文件；`xray run -test -confdir /etc/xray/conf.d` 通过后重启服务。`03_dns.json` 的 `servers` 是 DNS 配置，不需要改。
- 改写内容：`vnext[0].address/port` 提升为 `address/port`，`users[0].id/encryption` 提升为 `id/encryption`；`#flow`、`#encryption` 注释键原样保留。
- 验证：`systemctl is-active xray` 为 `active`；`curl -x http://127.0.0.1:8080 https://www.gstatic.com/generate_204` 返回 204（`out_aws_hk`，delay 144）；`xray api bi --server=127.0.0.1:10085 out_default` 正常列出候选；observatory 对 `probe.thu.cn` 探测正常。

### 部署跟进：172.16.0.231

- 目标机 `root@172.16.0.231`（主机名 `AliceHK`）用 `721322c-dirty` 启动失败：`failed to build outbound config with tag out_us_comet > ... VLESS: "address" is not set`。
- 6 个分片文件中仅 `34_outbound_us_comet_tail`、`36_outbound_jp_aws_tail` 仍用 nested `vnext`；`31_out_usque_tail` 是 masque，已是 flat `settings.address/port`。
- 处理：用脚本把 `vnext[0].address/port/id/encryption` 提升到 `settings` 顶层，`/tmp/xray-confd-new` 下 `xray run -test` 通过后备份到 `/etc/xray/conf.d.bak-20261208-1825`，覆盖两文件并重启。
- 验证：`systemctl` 为 `active (running)`，`NRestarts=0`；`xray api bi out_v4` 正常列出 `out_jp_aws`、`out_us_comet`；healthcheck 流量正常进入。
- 遗留：`out_us_comet`（`2602:ffc8:1:1::7:1443`）健康检查超时，直接 TCP 连接被拒绝，属节点侧故障，与本轮配置无关；balancer `out_v4` 继续使用存活节点。

### 部署跟进：172.16.0.251/252/253

- 三机均为 `721322c-dirty`、服务 `failed`；只有 `32_oubound_https_tail.json` 仍用 nested 写法，且是 HTTP 出站的 `servers` 数组。
- 与 VLESS 不同，HTTP 出站的 flat 字段是 `address`、`port`、`headers`，`servers[0].headers` 直接提升到 `settings` 顶层；无认证用户项。
- 处理：脚本转换后用 `xray run -test -confdir` 验证，备份并重启；备份目录 `251/252` 为 `/etc/xray/conf.d.bak-20261208-1828`，`253` 为 `/etc/xray/conf.d.bak-20261208-1829`。
- 验证：三机均为 `active (running)`、`NRestarts=0`；两枚 `out_hb_https_*` 出站的 observatory 状态均为 `alive`，目标 TCP 均可达。
- 该组配置文件 `24_inbound_socks5.json.none` 本来就不加载；`253` 另有 `21_inbond_http_253.json` 入站。

### 部署跟进：172.16.2.1

- 目标机 `root@172.16.2.1`（主机名 `E-THUCN`）用 `721322c-dirty` 启动失败：`failed to build outbound config with tag out_aws_jp > ... VLESS: "address" is not set`。
- `35_outbound_us_dedirock`、`36_outbound_aws_jp` 仍用 nested `vnext`；`33_outbound_alicehk_tail.json.none` 与 `23_inbond_xhttp.json.none` 本来就不加载。
- 处理：脚本转换后 `/tmp/xray-confd-new` 测试通过，备份到 `/etc/xray/conf.d.bak-20261208-1830`，覆盖两文件并重启。
- 验证：`active (running)`、`NRestarts=0`；`xray api bi out_default` 显示 `out_aws_jp` 为当前节点，两出站 observatory 均 `alive`；`curl -x http://127.0.0.1:8080 https://www.gstatic.com/generate_204` 返回 204，tproxy 流量恢复。

### 部署跟进：10.1.0.6

- 目标机 `root@10.1.0.6`（主机名 `DexSrv06`）用 `721322c-dirty` 启动失败，唯一 nested 出站是 `33_outbound_aliyun.json` 的 `out_aliyun_dexnet`（vless，`172.30.62.122:4443`）。
- 转换后保留 `vnext[0]."#address": "8.141.10.187"` 注释键，提升为 `settings` 下同名字段；备份 `/etc/xray/conf.d.bak-20261208-1831`。
- 验证：`active (running)`、`NRestarts=0`；`out_aliyun_dexnet` observatory `alive`；日志显示 `fakedns-tproxy-in` 与 `sniproxy-http` 流量均走该出站（delay 14）。
- 该机无 balancer；`21_inbond_http` 是 `dokodemo-door` 的 SNI 代理（监听 80），不能用 `curl -x` 当 HTTP 代理测试。
- 回查前六台的备份，发现 `172.16.0.1`、`172.16.2.1` 的 `out_aws_jp` 丢了 `vnext[0]."_address"` 备注，已补回 live 配置并通过 `xray run -test`。

### 部署跟进：172.16.0.33

- 目标机 `root@172.16.0.33`（主机名 `D-THUCN`）用 `721322c-dirty` 启动失败，唯一 nested 出站是 `31_outbound_cic.json` 的 `out_cic`（vless `172.16.0.1:1026`）。
- 转换时保留 `#address: 2402:f000:1:405:166:111:5:220`，备份 `/etc/xray/conf.d.bak-20261208-1835`。
- 验证：`active (running)`、`NRestarts=0`；observatory `out_cic` 为 `alive`。`curl -x http://127.0.0.1:8080 https://www.gstatic.com/generate_204` 返回 204，但该请求按 CN CIDR 分流走了 `direct`，不能作为 `out_cic` 的验证证据。
- 入站：`http-in` 0.0.0.0:8080、`haproxy` 127.0.0.1:512、`socks-in` 1088。

### 部署跟进：172.16.0.3

- 目标机 `root@172.16.0.3`（主机名 `TXTHU`）用 `721322c-dirty` 启动失败，唯一 nested 出站是 `31_outbound_cic.json` 的 `out_cic`（vless `[2402:f000:1:405:166:111:5:220]:3443`）。
- 无注释键丢失；备份 `/etc/xray/conf.d.bak-20261208-1835`，覆盖后重启。
- 验证：`active (running)`、`NRestarts=0`；observatory `out_cic` 为 `alive` 且为 balancer 当前节点；日志显示 `haproxy` 真实流量走 `out_cic`（delay 22）。`curl -x http://127.0.0.1:8080` 同样被 CN CIDR 分流到 `direct`，不能作为该出站证据。

## 2026-11-27 跟进上游 `4d0bfb4d`

- 目标：将官方 `XTLS/Xray-core` `main` 同步到 `4d0bfb4d0d543f9efa4efcc5301d715c5c6ec768`（`v26.11.9` 之后 45 个提交，本轮新增 17 个），保留本地 Champion、observatory 质量反馈、relay 反馈边界、reload、HTTP CONNECT 复用、TLS `allowInsecure`、SplitHTTP XMux 默认、公网明文出站、VLESS reverse 用户 forward 能力与本地健康检查 HTTP 204 语义，并把已验证结果发布到 `origin/main`。
- 基线：本地 `main` 与 `origin/main` 均为 `473e32b8`；共同基线为 `74cbdf46d8176cd08ebc4b71384c2f506f3b6156`；相对共同基线本地独有 60 个提交、上游独有 17 个提交。
- 上游范围：121 个文件（+4910/-5274）。主要变更：VLESS Multiplex/Reverse 重构（#7364），删除 `common/mux`、`app/reverse` 与 `proxyman.MultiplexingConfig`，Mux 只走 VLESS/VMess 出站的 `settings.multiplex`；XDRIVE 客户端自动启用 Multiplex（并发至少 128），服务端拒绝非 Mux/Rvs 请求；XHTTP 客户端使用 VLESS Multiplex 时只打印警告；VLESS 出站 UDP/443 丢弃改进；Hysteria UDP 转发优化与 quic-go 升级；`common/bytespool`、`common/buf` 池化数组指针；SS2022 修复；DNS 出站 TCP 加锁；WebSocket、XHTTP 服务端改用 `task.Periodic`；TUN 文件整合与 Wintun `guid`；XDNS `alphabet`；`DialSystem` 解析失败打印域名；依赖升级（x/net 0.63.0、blake3 1.5.1）；README、SECURITY.md、CONTRIBUTING.md。
- 兼容性与部署影响：出站级 `"mux"` 不再生效，启动时打印 `The legacy "mux" setting is ignored.` 警告并改用普通连接，需要 Mux 的 VLESS/VMess 出站须改写为 `settings.multiplex`；顶层 `"reverse"`（旧 bridge/portal）启动报 removed 错误，须改用 VLESS Reverse Proxy。上线前须检查真实配置是否使用这两种写法。
- 隔离目录：`/tmp/xray-core-upstream-sync-20261127-4d0bfb4d`；同步分支：`sync/upstream-20261127-4d0bfb4d`；主工作树只有未跟踪 `.codegraph/`、`.pi/`，保持原样。
- 冲突预判：`git merge-tree --write-tree` 预测 5 处冲突：`app/proxyman/outbound/handler.go`、`infra/conf/xray.go`、`proxy/vless/inbound/inbound.go` 文本冲突，`app/reverse/bridge.go` 修改/删除冲突，`app/reverse/bridge_test.go` 被改名检测移到 `proxy/vless/reverse/bridge_test.go` 的位置冲突；实际一致。

### 合流与兼容处理

- 合并提交：`54dff84fcae28689ff5356e584aa58d1171d1214`，父提交为本地 `473e32b8` 和官方 `4d0bfb4d`。
- `app/proxyman/outbound/handler.go`：采用上游删除出站层 mux/xudp 分支并处理 `DeferWriterClose`；保留质量上报器注入、`newRelayAwareLink` 包装、ForceIP 解析失败的 `SubmitOutboundDialFailureToOriginator` 与 relay 前的 `SubmitOutboundPreRelayProxyFailureToOriginator`。
- `proxy/vless/inbound/inbound.go`：Rvs 请求改用上游 `PublicEndpoint.Accept`；继续删除 reverse 用户禁止 forward 的检查（既定语义）。原本地 Rvs 嗅探注释块只打日志，已删除。
- `infra/conf/xray.go`：采用上游 `validateXDrive(ts, ss, pl)` 新签名；继续不恢复 `validateOutboundTransportSecurity`，`infra/conf/vless.go` 同步删除为该校验保存 `Encryption`、`Address` 的两行。
- `app/reverse/bridge.go`、`bridge_test.go`：接受上游删除。上游 VLESS outbound 构造 reverse 上下文时已写入 `Inbound.Tag`，Multiplex 服务端 `handleStatusNew` 复制该 inbound，本地 BridgeWorker 补 tag 逻辑不再需要。
- 质量探测迁移：`proxy/vless/multiplex/client.go` 的 `Client.Dispatch` 遇到 `extension.IsFreshQualityProbe(ctx)` 返回未处理，探测改走独立拨号，覆盖 VLESS 与 VMess。原逻辑在 outbound handler 的 mux 分支。XDRIVE 不上报 QUIC 传输事件，不会触发 fresh 探测，无需单独处理。
- access log 迁移：上游新 `multiplex.Dispatch` 阻塞到子流结束，Multiplex 与 reverse portal 流的 access log 会推迟到连接关闭。已在子流获准后调用 `log.RecordAccessMessageFromContext(ctx)`，`MarkLogged` 防止与 dispatcher 兜底重复记录。
- 信号清理：删除已无生产者的 `mux_failure`（`OutboundSignalMuxFailure`、`SubmitOutboundMuxFailureToOriginator`、`app/observatory/runtime_feedback.go` 分支、`docs/champion.md` 信号列表）。Multiplex 准入失败经 `Process` 返回，按 `pre_relay_proxy_failure` 处理，反馈效果不变。
- 回归测试：`proxy/vless/multiplex/client_test.go` 新增 `TestClientFreshQualityProbeBypassesMultiplex`（TCP 与 UDP/443）与 `TestDispatchRecordsAccessLogAfterAdmission`；分别移除对应补丁后，两项均失败。
- 语义复核：相对新基线的本地补丁集仍为 105 个文件，除移除 `app/reverse` 两个文件、新增 `proxy/vless/multiplex/client.go` 与 `client_test.go` 外，文件列表与上一轮一致；dispatcher 嗅探预算与 access log、`transport/internet/dialer.go` 拨号成功日志自动合并后保留。

### 验证记录

环境：Linux amd64、Go 1.27.3；使用 `GOTOOLCHAIN=local`、`-mod=readonly`、`-count=1`。

- `go build ./...` 与 `go test -run '^$' ./...`（全部测试包编译）通过。
- 冲突与迁移相关：`./proxy/vless/... ./proxy/vmess/... ./infra/conf/... ./app/dispatcher ./app/observatory/... ./app/metrics ./proxy/freedom ./app/proxyman/outbound ./common/log` 通过；`./common/session`、`./features/extension` 无测试文件，随全量编译通过。
- 上游受影响的 40 个测试包通过；`./transport/internet/tls` 的 `TestECHDial` 依赖外部 Cloudflare ECH，跳过后通过。
- 补齐 `resources/geoip.dat`、`resources/geosite.dat` 后，`./common/geodata ./app/dns ./features/dns/... ./app/geodata` 通过；`./app/router` 全包排除 4 个基线既有失败用例后通过；资源未提交，随隔离目录删除。`./app/dns` 的 `TestTCPLocalNameServerWithCache` 依赖外网 `8.8.8.8`，首轮缓存比对抖动，复跑 2 次通过。
- `./testing/scenarios` 72 个顶层测试全部通过（含 ReverseProxy、VMess GCM Mux/MuxUDP）；加入 access log 补丁后复跑 `TestReverseProxy`、`TestVless*` 6 项、`TestVMessGCMMux`、`TestVMessGCMMuxUDP` 通过。
- race：Champion/router 聚焦用例、`./app/observatory/... ./app/metrics ./app/dispatcher ./proxy/freedom ./proxy/vless/... ./proxy/vmess/... ./common/log`、`./app/proxyman/outbound -skip '^TestTagsCache$'`、SplitHTTP `TestQUICQuality*` 通过。
- 交叉编译：`CGO_ENABLED=0` 下 windows/amd64、windows/arm64、darwin/arm64、darwin/amd64、freebsd/amd64、openbsd/amd64、linux/arm64、linux/386、linux/mips64le 的 `go build ./...` 通过。
- `infra/vformat -mode check`、`infra/vprotogen -mode check`、`gofmt -l`、`git diff --cached --check` 通过。
- 主工作树快进后复验：`go build ./...`；`go test -run '^$' ./...`；`./proxy/vless/... ./proxy/vmess/... ./infra/conf/... ./app/observatory/... ./app/dispatcher` 通过；`./app/proxyman/outbound -race -skip '^TestTagsCache$'` 通过。

### 已确认的验证限制

- `./app/router` 全包仍有 4 个基线既有失败用例：`TestRouterScriptBalancerReload`、`TestRouterScriptConcurrentBalancerReload`、`TestSimpleBalancer` 报 `X is not in context.`，`TestLocalOSRule` 报 `this rule has no effective fields`；本轮未修改。
- `TestTagsCache` 在 race 下的数据竞争属上游问题，本轮跳过。
- `go vet`：上一轮记录的 `infra/conf/xray.go:644:3: unreachable code` 随上游清理消失。`proxy/vmess/encoding/commands.go:33:2`、`:67:2` 的 unreachable code 为上游既有（该文件与上游无差异）；`app/observatory/runtime_feedback.go:281:12`、`:283:8` 复制含 `protoimpl.MessageState` 的 proto 值（copylocks）为本地既有问题；`app/router/command/command.go:169` 的 cancel 警告为既有。以上均在 `473e32b8` 基线复现，本轮未修改。
- 本轮未编译 android/arm64；未运行全仓 `go test ./...`、真实 TUN/WFP 设备、Windows/macOS 运行验证、外部 ECH/DNS/XDRIVE 存储或生产部署。

- [x] 刷新上游与 origin，核对分叉、冲突和双方修改交集
- [x] 在隔离 worktree 合流并解决 5 处冲突，把质量探测绕过与 access log 时机迁到 VLESS Multiplex
- [x] 完成上游变更、本地功能、场景测试和跨平台编译验证
- [x] 提交合流、快进主工作树并推送 `origin/main`
- [x] 补充同步记录并核验最终远端状态
- 推送结果：合流提交 `54dff84f` 已普通推送，`git ls-remote origin refs/heads/main` 与本地一致；本记录提交随后推送并核验。

## 2026-11-23 跟进上游 `74cbdf46`

- 目标：将官方 `XTLS/Xray-core` `main` 同步到 `74cbdf46d8176cd08ebc4b71384c2f506f3b6156`（`v26.11.9` 之后 28 个提交），保留本地 Champion、observatory 质量反馈、relay 反馈边界、reload、HTTP CONNECT 复用、TLS `allowInsecure`、SplitHTTP XMux 默认、公网明文出站与本地健康检查 HTTP 204 语义，并把已验证结果发布到 `origin/main`。
- 基线：本地 `main` 与 `origin/main` 均为 `10edb331`；共同基线为 `a4a3dff5b20c2faae567b742c172c7b95e75c083`；相对共同基线本地独有 57 个提交、上游独有 52 个提交。
- 上游范围：193 个文件（+9586/-3130）。主要变更：Freedom `finalRules` 改名 `firewall` 并新增 `reply`；Block/Blackhole 出站并入 Freedom，`proxy/blackhole` 删除；Freedom `proxyProtocol` 迁到 `proxy-protocol` TCP finalmask；出站避免与内置 DNS 循环依赖；Mux 写入与连接上限调整；Hysteria Brutal 与 quic-go 升级；XMC finalmask（native 帧填充与旧版不兼容）；XDRIVE；TUN WFP 与 IPv6；uTLS 改用 XTLS fork 且默认 `hellochrome_155`；geodata、routing process、HTTPUpgrade、gRPC、XHTTP/3 修复；构建 tag 清理；移除 `XRAY_CONE_DISABLED`；依赖升级（compress v1.20.4 修复 CVE-2026-116591、grpc 1.85.0、x/net 0.62.0、brotli 换为 go-brrr）；`v26.11.9` 版本提交。
- 兼容性：`finalRules`、Freedom `proxyProtocol`、`blackhole` 出站均保留为弃用写法，启动时打印弃用警告，不阻断旧配置。
- 隔离目录：`/tmp/xray-core-upstream-sync-20261122-74cbdf46`；同步分支：`sync/upstream-20261122-74cbdf46`；主工作树中用户未提交的 Champion 改动（6 个文件）与未跟踪 `.codegraph/`、`.pi/` 保持原样，未提交。
- 冲突预判：`git merge-tree --write-tree` 预测 4 处冲突：`app/proxyman/outbound/handler.go`、`infra/conf/blackhole.go` 文本冲突，`proxy/blackhole/blackhole.go`、`proxy/blackhole/blackhole_test.go` 修改/删除冲突；实际一致。

### 合流与兼容处理

- 合并提交：`8c1d834f326d5aab9c85a423876b6af062943c08`，父提交为本地 `10edb331` 和官方 `74cbdf46`。
- `app/proxyman/outbound/handler.go`：合入上游分支，DNS 来源连接（`session.SkipDNSResolveFromContext`）跳过 `targetStrategy` 解析；ForceIP 解析失败时仍调用 `session.SubmitOutboundDialFailureToOriginator`。本地 relay、质量与 Mux 失败反馈不变；上游 XDRIVE 并发 128 与 `MaxConnection` 1024 自动合入。
- 本地健康检查迁移：上游删除 `proxy/blackhole`，`infra/conf/blackhole.go` 改为构造 Freedom block 规则的弃用别名。本地把 `response.type = "health"` 映射为 `freedom.Reply{Type: "health"}`；`proxy/freedom/freedom.go` 的 `buildRule` 写入新增的 `http204response`；`infra/conf/freedom.go` 的 `firewall[].reply.type` 同步接受 `"health"`。
- 部署影响：旧服务端配置 `"protocol": "blackhole"` + `response.type = "health"` 继续返回 HTTP 204，只多一条弃用警告；新配置可改写为 freedom `firewall: [{"action": "block", "reply": {"type": "health"}}]`。
- 回归测试：`infra/conf/blackhole_test.go` 的 health 用例改为断言 Freedom 配置；新增 `infra/conf/freedom_test.go` `TestFreedomFirewallHealthReply` 与 `proxy/freedom/freedom_test.go` `TestFirewallHealthReply`（读出 204 响应）。
- 文档：`docs/glossary.md` 本地健康检查条目改为 freedom `firewall[].reply.type = "health"`，并注明 blackhole 写法已弃用；`docs/adr/0001-champion-hybrid-quality.md` 的证据表固定在旧源码基线，本轮不改。
- 语义复核：`app/metrics/metrics.go` 同时保留上游 `http.Server` 关闭与本地 `champion` debug vars；`infra/conf/xray.go` 保留本地移除的明文出站校验；`proxy/http/server.go`、`transport/internet/splithttp/dialer.go`、`infra/conf/transport_method.go`、Linux sockopt/hub 文件按上游合入；`go.mod`、`go.sum` 与上游一致。
- 本地补丁逐文件比对：除 blackhole 到 Freedom 的迁移外，相对新基线的本地补丁集与上一轮一致，无丢失。

### 验证记录

环境：Linux amd64、Go 1.27.3；使用 `GOTOOLCHAIN=local`、`-mod=readonly`、`-count=1`。

- `go build ./...` 与 `go test -run '^$' ./...`（全部测试包编译）通过。
- 冲突相关：`./proxy/freedom ./infra/conf ./app/proxyman/outbound ./app/metrics` 通过。
- 上游受影响模块：`./common/mux ./proxy/http ./proxy/socks ./proxy/vmess/... ./transport/internet/udp ./transport/internet/httpupgrade ./transport/internet/grpc/... ./transport/internet/splithttp ./transport/internet/reality ./transport/internet/finalmask/... ./transport/internet/hysteria/... ./common/buf ./common/net ./proxy/tun ./proxy/wireguard ./common/protocol/quic ./app/dns/fakedns ./proxy/shadowsocks ./common/geodata/strmatcher ./app/stats/... ./app/policy ./app/log/...` 通过；`./transport/internet/tls -skip '^TestECH'`、`./transport/internet/xdrive -skip '^TestLive'`、`./proxy/masque ./transport/internet/masque/... -skip 'Cloudflare'` 通过。
- 补齐 `resources/geoip.dat`、`resources/geosite.dat` 后，`./common/geodata ./infra/conf ./app/dns ./features/dns/... ./app/geodata` 通过；`./app/router` 全包排除 4 个基线既有失败用例后通过；资源未提交，随隔离目录删除。
- `./main ./app/router/command ./common/log ./app/reverse ./core ./proxy/vless/... ./proxy/trojan/... ./proxy/shadowsocks_2022 ./proxy/dns ./transport/internet ./transport/internet/tcp ./transport/internet/websocket ./common/platform/... ./common/lua` 通过。
- `./testing/scenarios` 31 个场景通过：Commander 5 项、PassiveConnection、Blackhole、Forward、UDPConnection、DomainSniffing、HTTP 6 项、Socks 3 项、VLESS 5 项（含 XTLS Vision、REALITY、BlockDelay）、VMess GCM/UDP/Mux 4 项、VMessClosing、ZeroBuffer、ReverseProxy。
- race：Champion/router 聚焦用例、`./app/observatory/... ./app/metrics ./app/dispatcher ./common/mux ./common/session ./proxy/freedom ./proxy/wireguard`、`./app/proxyman/outbound -skip '^TestTagsCache$'`、SplitHTTP `TestQUICQuality*` 通过。
- 交叉编译：`CGO_ENABLED=0` 下 windows/amd64、windows/arm64、darwin/arm64、darwin/amd64、freebsd/amd64、openbsd/amd64、linux/arm64、linux/386、linux/mips64le 的 `go build ./...` 通过；windows `go vet ./proxy/tun ./transport/internet/tcp ./transport/internet/udp` 通过。
- `infra/vformat -mode check`、`infra/vprotogen -mode check`、`gofmt -l`、`git diff --cached --check` 通过。
- 主工作树快进后复验（包含用户未提交的 Champion 改动）：`go build ./...`；`./app/router -run 'Test(Champion|BalancingRuleBuildChampion|RouterChampion|ReloadRules|ObservatoryOverlay)'` 普通与 race；`./proxy/freedom ./infra/conf ./app/metrics ./app/observatory/... ./app/proxyman/outbound ./main` 通过。

### 已确认的验证限制

- `./app/router` 全包仍有 4 个基线既有失败用例：`TestRouterScriptBalancerReload`、`TestRouterScriptConcurrentBalancerReload`、`TestSimpleBalancer` 报 `X is not in context.`，`TestLocalOSRule` 报 `this rule has no effective fields`。已在 `10edb331` 基线复现；本轮未修改。
- `TestTagsCache` 在 race 下报数据竞争：`Manager.AddHandler` 写 `tagsCache`，`Select` 无锁读取。纯上游 `74cbdf46` 同样复现，属上游问题；本轮未修改。
- `TestECHDial` 依赖外部 Cloudflare ECH，本机报 `tls: server rejected ECH`，已跳过。
- android/arm64 普通链接报 `github.com/wlynxg/anet: invalid reference to net.zoneCache`，纯上游同样失败；上游发布流程使用 `-ldflags=-checklinkname=0`，加该参数后 `./main` 编译通过。
- `go vet ./infra/conf` 报上游既有的 `infra/conf/xray.go:644:3: unreachable code`（legacy reverse 移除后的残留）；本轮未修改。
- 未运行全仓 `go test ./...`、真实 TUN/WFP 设备、Windows/macOS 运行验证、外部 ECH/DNS/XDRIVE 存储或生产部署。

- [x] 刷新上游与 origin，核对分叉、冲突和双方修改交集
- [x] 在隔离 worktree 合流并解决 4 处冲突，把本地健康检查迁到 Freedom firewall reply
- [x] 完成上游变更、本地功能、场景测试和跨平台编译验证
- [x] 提交合流、快进主工作树并推送 `origin/main`
- [x] 补充同步记录并核验最终远端状态
- 推送结果：合流提交 `8c1d834f` 已普通推送，`git ls-remote origin refs/heads/main` 与本地一致；本记录提交随后推送并核验。

## 2026-11-01 跟进上游 `a4a3dff5` / `v26.10.31`

- 目标：将官方 `XTLS/Xray-core` `main` 同步到 `a4a3dff5b20c2faae567b742c172c7b95e75c083`（`v26.10.31`），保留本地 relay 反馈边界、质量快照缓存、reload 退出码、Champion、observatory、TLS `allowInsecure`、SplitHTTP XMux 默认与公网明文出站语义，并把已验证结果发布到 `origin/main`。
- 基线：本地 `main` 与 `origin/main` 均为 `5930d08e`；共同基线为 `0afec66085a85191e9dd2a4a6646c7c9a94688d1`；相对共同基线本地独有 53 个提交、上游独有 10 个提交。
- 上游范围：111 个文件，包含 `protoc-gen-go` 1.36.12 全量 pb.go 再生成、HTTP inbound 短 100 Continue、XHTTP `h2Params`、QUIC ClientHello CRYPTO 间隙校验、geodata 流式 gzip 下载、MPTCP 默认关闭、TUN WFP 端口规则，以及 `v26.10.31` 版本提交。
- 隔离目录：`/tmp/xray-core-upstream-sync-20261031-a4a3dff5`；同步分支：`sync/upstream-20261031-a4a3dff5`；主工作树的未跟踪 `.codegraph/`、`.pi/` 未提交。
- 冲突预判：`git merge-tree --write-tree HEAD FETCH_HEAD` 只预测 `proxy/http/server_test.go` 一处文本冲突，实际一致。

### 合流与兼容处理

- 合并提交：`356b4d143d2557079d806e7bc3805801306ab581`，父提交为本地 `5930d08e` 和官方 `a4a3dff5`。
- `proxy/http/server_test.go` 冲突：保留本地 keep-alive 与 1xx 写错误测试，合入上游短 100 Continue 和 `OneByteReader` 回归；`server.go` 同时保留本地 1xx 写错误处理与上游 `Peek(12)` 修复。
- `infra/conf/transport_method.go` 自动合并：保留本地 SplitHTTP `maxConcurrency=8..16`、`hMaxReusableSecs=2400..3200` 默认值，同时接纳 XHTTP `h2Params`。
- 生成文件按本地 proto 校验通过，保留 ReloadRoutingConfig、StrategyChampionConfig 和 `allow_insecure` 字段；`go.mod` 随上游升级 protobuf 1.36.12、protoc-gen-go-grpc 1.6.2。
- 本地 relay 反馈、质量快照缓存、reload 退出码与 XTLS padding 修复未受上游合流影响。

### 验证记录

环境：Linux amd64、Go 1.27.3；使用 `GOTOOLCHAIN=local`、`-mod=readonly`、`-count=1`。

- `go build -mod=readonly ./...` 通过；`./proxy/http ./common/protocol/tls ./app/geodata ./transport/internet/splithttp ./main` 通过。
- 补齐本地 `resources/geoip.dat`、`resources/geosite.dat` 后，`./infra/conf` 全包通过；`./app/router` 全包排除 4 个基线既有失败用例后通过；资源已删除，未提交。
- `./proxy/tun -run 'Test(TCP|UDP|Checksum|Handler|NewStack|Ports|Fragments)'` 通过；`GOOS=windows GOARCH=amd64 go build -mod=readonly ./proxy/tun` 通过。
- 本地功能聚焦与 race：Champion/router、observatory/burst、dispatcher、proxyman/outbound、SplitHTTP QUIC quality、HTTP CONNECT/1xx 相关用例通过。
- `infra/vformat -mode check`、`infra/vprotogen -mode check`、`git diff --cached --check` 通过。

### 已确认的验证限制

- `./app/router` 全包仍有基线已存在的 `TestRouterScriptBalancerReload`、`TestRouterScriptConcurrentBalancerReload`、`TestSimpleBalancer` 因测试未注入 Xray context panic，`TestLocalOSRule` 因 `this rule has no effective fields` 失败；本轮未修改。
- 未运行全仓 `go test ./...`、真实 TUN/WFP 设备、Windows 运行验证、外部 ECH/DNS 或生产部署。

- [x] 刷新上游与 origin，核对分叉、冲突和双方修改交集
- [x] 在隔离 worktree 合流并解决 HTTP 测试冲突，保留本地补丁
- [x] 完成上游变更、本地功能和必要的跨平台编译验证
- [x] 提交合流、快进主工作树并推送 `origin/main`
- [x] 补充同步记录并核验最终远端状态
- 推送结果：合流提交 `356b4d14` 已普通推送，`git ls-remote origin refs/heads/main` 与本地一致；本记录提交随后推送并核验。

## 2026-10-31 跟进上游 `0afec660` / `v26.10.29`

- 目标：将官方 `XTLS/Xray-core` `main` 同步到 `0afec66085a85191e9dd2a4a6646c7c9a94688d1`（`v26.10.29`），保留本地 Champion、observatory、reload、HTTP CONNECT 复用、TLS `allowInsecure`、SplitHTTP XMux 默认与公网明文出站语义，并把已验证结果发布到 `origin/main`。
- 基线：本地 `main` 与 `origin/main` 均为 `eb99f59a`；共同基线为 `92ccc939aaf4f8965f369cf0b142e005aeaa11d5`；相对共同基线本地独有 50 个提交、上游独有 32 个提交。
- 上游范围：89 个文件，包含 XDRIVE S3/H3/XMUX、WebSocket 正常关闭、geodata 下载限制与内置私有网段、Finalmask inbound filter、TUN/WireGuard 轻量栈修复、Sockopt 与 Windows/Darwin 修复、DNS 劫持缓冲、adrules 与文件扩展名校验、新的 `infra/vprotogen` 生成工具链，以及 `v26.10.29` 版本提交。
- 隔离目录：`/tmp/xray-core-upstream-sync-20261029-0afec660`；同步分支：`sync/upstream-20261029-0afec660`；主工作树的未跟踪 `.codegraph/`、`.pi/` 未提交。
- 冲突预判：`git merge-tree --write-tree HEAD FETCH_HEAD` 预测 `infra/conf/transport_test.go`、`infra/conf/xray.go`、`proxy/http/client.go` 三处文本冲突，实际一致。

### 合流与兼容处理

- 合并提交：`09499e31594aaa1b81fe92f9bb82ef6d7d33d982`，父提交为本地 `eb99f59a` 和官方 `0afec660`。
- `infra/conf/xray.go` 继续删除 `requiresTransportSecurity` 与 `validateOutboundTransportSecurity`，保留本 fork 允许公网 VLESS `encryption: "none"`、无 TLS Trojan 的自用语义；接纳上游 inbound 模块后置初始化。
- `infra/conf/transport_test.go` 保留本地 TLS `allowInsecure` 与 SplitHTTP XMux 默认值测试，合入上游 XDRIVE H3/S3/XMux 测试。
- `proxy/http/client.go` 保留本地池化 `bufio.Reader`、`BufferedConn` 与连接复用；接纳上游 server-first 500ms 首包超时，CONNECT 预读字节继续由 `BufferedConn` 保留，未引入上游独立的 `earlyDataConn` 实现。
- `infra/conf/transport_method.go` 自动合并：保留本地 SplitHTTP `maxConcurrency=8..16`、`hMaxReusableSecs=2400..3200` 默认值，同时接纳 XDRIVE 的 S3、H3 与 XMux 配置。
- `transport/internet/tls/config.go` 同时保留本地 `allowInsecure` 语义与上游 master key log `0600` 权限。
- 使用上游新的 `infra/vprotogen` 工具链（`go tool protoc-gen-go`）重新生成 `app/router/config.pb.go`、`transport/internet/tls/config.pb.go`，保留本地 Champion 与 `allow_insecure` 字段；`-mode check` 通过。

### 验证记录

环境：Linux amd64、Go 1.27.3；使用 `GOTOOLCHAIN=local`、`-mod=readonly`、`-count=1`。

- `go build -mod=readonly ./...` 通过；`go run -mod=readonly ./infra/vformat/main.go -mode check -pwd ./` 与 `git diff --check` 通过。
- `go test -mod=readonly ./infra/conf`（全包）通过；`./proxy/http ./proxy/socks ./proxy/dns ./proxy/blackhole ./transport/internet/websocket ./transport/internet/finalmask/...` 通过；`./proxy/freedom` 无测试文件，仅编译。
- `go test -mod=readonly ./transport/internet/xdrive -skip '^TestLive'`、`./proxy/tun -run 'Test(TCP|UDP|Checksum|Handler|NewStack|Ports|Fragments)'`、`./common/platform/...`、`./common/geodata`、`./app/geodata`、`./app/dns`、`./common/lua`、`./transport/internet/reality`、`./transport/internet/tls` 聚焦用例通过。
- 本地功能聚焦与 race：`./app/router` Champion/Reload/Routing 用例、`./app/observatory/... ./app/metrics ./common/mux ./proxy/wireguard`、`./app/proxyman/outbound`、`./transport/internet/splithttp -run '^TestQUICQuality'` 均通过。
- 使用 `tasks/lessons.md` 记录的稳定地址补齐本地 `resources/geoip.dat`、`resources/geosite.dat` 后，`./common/geodata` 全包、`./infra/conf` 全包与 `./app/router -run 'Test(ChinaSites|RoutingRule|Process)'` 通过；资源保持未跟踪。

### 已确认的验证限制

- `./app/router` 全包仍有合流前已存在的 `TestRouterScriptBalancerReload`、`TestRouterScriptConcurrentBalancerReload` 与 `TestSimpleBalancer` 因测试未注入 Xray context 在 `ReloadRules -> InjectContext` panic；已在基线 `eb99f59a` 复现，本轮未修改。
- `TestLocalOSRule` 在基线与合流后均因 `this rule has no effective fields` 失败，属既有测试/环境问题，未在本轮修改。
- 未运行全仓 `go test ./...`、真实 TUN/WFP 设备、外部 ECH/DNS、XDRIVE live storage、Windows/macOS 运行验证或生产部署。

- [x] 评估上游差异、共同基线、双方修改交集与冲突范围
- [x] 在隔离 worktree 合流并解决冲突，保留本地补丁语义
- [x] 完成受影响模块、本地功能和 race 聚焦验证
- [x] 创建中文合并提交并快进主工作树
- [x] 推送 `origin/main` 并核验远端哈希与最终工作区
- 推送结果：`09499e31` 已普通推送，`git ls-remote origin refs/heads/main` 与本地 `HEAD` 一致；本记录提交随后推送。

## 2026-10-18 跟进上游 `92ccc939`

- 目标：将官方 `XTLS/Xray-core` `main` 同步到 `92ccc939aaf4f8965f369cf0b142e005aeaa11d5`（`v26.10.17`），维护自用 fork 的本地补丁语义，并把已验证结果发布到 `origin/main`。
- 基线：本地 `main` 与 `origin/main` 均为 `7e48be8580cfd59c8eac1dd63c0551a96bbb83a8`；共同基线为 `c77a4d0e4932a53f3eeafafdfef877b56fd660ad`；相对共同基线本地独有 45 个提交、上游独有 15 个提交。
- 上游范围：Lua 默认沙箱与特权脚本签名、XDNS DoH、geodata 安全校验与下载、TUN/WireGuard 轻量 TCP/IP 栈、XDRIVE、Sockopt 取消绑定后的拨号、Go 1.27.3 兼容、REALITY/依赖更新，以及 v26.10.17 版本提交。
- 隔离目录：`/tmp/xray-core-upstream-sync-20261018-92ccc939`；同步分支：`sync/upstream-20261018-92ccc939`；主工作树的未跟踪 `.codegraph/` 未触碰。
- 冲突预判：`git merge-tree --write-tree HEAD FETCH_HEAD` 只预测 `infra/conf/transport_test.go`、`infra/conf/xray.go`、`main/run.go`、`transport/internet/reality/reality.go` 四个文本冲突。

### 合流与兼容处理

- 合并提交：`42f04d45`，父提交为本地 `7e48be85` 和官方 `92ccc939`。
- `infra/conf/xray.go` 接纳上游 XDRIVE 的 VLESS 加密、Mux、Flow、Testpre 和监听端口校验；删除上游重新带回的 `validateOutboundTransportSecurity` 及公网地址明文限制，继续保持本 fork 允许公网 VLESS `encryption: "none"`、无 TLS Trojan 的自用语义。
- `infra/conf/transport_test.go` 合并上游 XDRIVE 回归覆盖与本地 TLS `allowInsecure`、SplitHTTP XMux 默认值测试；`main/run.go` 同时保留本地 `pidfile` 入口和上游 Lua 特权签名恢复提示。
- `transport/internet/reality/reality.go` 接纳上游标准库 `crypto/mldsa`、`crypto/hkdf`、ECDH 错误处理和 Go 1.27 兼容改动，同时把本地 ML-DSA 公钥缓存与 `randRange` 迁移到标准库 API；`reality_test.go` 随依赖移除 `circl` 改用 `crypto/mldsa` 生成测试公钥。
- `go.mod` / `go.sum` 按上游更新 `reality`、`x/crypto`、`x/net`、`x/sync`、brotli、compress、x/text、x/tools 等版本，移除已由标准库替代的 `circl`，保留上游对 gVisor 的间接依赖声明。

### 验证记录

环境：Linux amd64、Go 1.27.2；测试使用 `GOTOOLCHAIN=local`、`-mod=readonly`，新上游模块仅下载到本地 Go 模块缓存。

- `GOPROXY=https://proxy.golang.org,direct GOTOOLCHAIN=local go test -mod=readonly -p=4 -count=1 -timeout=240s ./infra/conf -run 'Test(OutboundWithoutTransportSecurity|XDrive|TLSConfigAllowInsecure|SplitHTTPConfigDefaultXmux|HeaderCustom|VLess|XrayConfig|Mux|Socket|SplitHTTP|Masque|Tun|WireGuard)'`：通过。
- `... go test ... ./transport/internet/reality ./main ./core ./proxy/masque ./transport/internet/xdrive`：通过。
- `... go test ... ./common/lua`、`./proxy/tun ./proxy/wireguard`、`./transport/internet/finalmask/noise ./transport/internet/finalmask/xdns`、`./proxy/shadowsocks_2022 ./app/observatory/burst`、`./app/geodata -run 'Test(Load|Download|Geo|Mph|Compact|Decode)'`、`./transport/internet -run '^TestSkipDNSServers$'`：均通过。
- 本地补丁 race：`./app/router -run 'Test(Champion|BalancingRuleBuildChampion|RouterChampion|ReloadRules|RoundRobinStrategy|RandomStrategy|LeastPingStrategy|LeastLoadStrategy|SimpleRouter|RoutingRule)'`、`./app/observatory/... ./app/metrics ./common/mux ./proxy/wireguard`、`./app/proxyman/outbound -run '^Test(Interfaces|Outbound|RelayAware)'`、`./transport/internet/splithttp -run '^TestQUICQuality'`：均通过。
- `go run -mod=readonly ./infra/vformat/main.go -mode check -pwd ./`、`git diff --cached --check` 和 `git diff --check`：通过。

### 已确认的验证限制

- 首轮无 `-run` 的 `./infra/conf` 全包测试在既有 `TestGeodataConfig` 处因缺少 `../../resources/geoip.dat` panic；未下载资源文件，也未把这个环境依赖失败误报为同步回归。聚焦配置回归已通过。
- 本轮未运行全仓 `go test ./...`、真实 geodata 文件加载、外部 ECH/DNS、真实 TUN/WFP 设备、存储 live tests 或生产部署验证。

- [x] 核验官方目标、工作区、fork 远端、分歧和冲突范围
- [x] 在隔离 worktree 合流并保留本地补丁语义
- [x] 完成受影响模块、本地功能和 race 聚焦验证
- [x] 创建中文合并提交并补充本同步记录
- [x] 主工作树快进到已验证提交并推送 `origin/main`，核验远端哈希与最终工作区
- 推送结果：同步提交先推送到 `5d0d3ee95c4d2dbda024f11b7da0f061c88d27af`，随后收尾记录提交均已普通推送；最终 fetch 核验 `HEAD` 与 `origin/main` 相同，`git rev-list --left-right --count HEAD...origin/main` 为 `0 0`。

## 2026-10-06 跟进上游 `7da5dae6`

- 目标：合入官方 `XTLS/Xray-core` 最新 `main`，保留本地 Champion、质量观测、reload、Blackhole health、TLS 和 XMux 定制。
- 基线：本地 `main` 与远端 `origin/main` 均为 `b5ac640c40fb1435e523c9f92a7e70531c098d7c`；共同上游基线为 `e5e85ca9`，双方独有提交为 `38 / 20`。
- 固定目标：`7da5dae6502b787fc6d903863e9a6c5043d107a2`；上游新增 20 个提交、98 个文件，`git merge-tree --write-tree HEAD FETCH_HEAD` 无冲突。
- 影响文件：上游变更涉及 XDNS/FinalMask、Noise、SS2022、TUN、WireGuard、geodata、Mux、QUIC、gRPC、HTTPUpgrade 和 API；与本地已提交定制共同修改的文件仅为 `transport/internet/memory_settings.go`、`transport/internet/splithttp/dialer.go`。
- 工作区保护：原有 `infra/conf/vless.go`、`infra/conf/xray.go`、`infra/conf/xray_test.go`、`tasks/todo.md` 保持未提交；`.codegraph/` 保持原状。隔离验证时复制三个配置文件的补丁，不将其纳入上游合并提交。
- 完成标准：上游目标成为本地 `main` 祖先；相关聚焦测试、必要 race 和格式检查通过；原有配置改动完整保留并通过测试。本轮未获得推送授权，交付本地同步结果。
- 验证范围：使用已有本地依赖，检查上游受影响模块、本地质量/路由/健康检查功能和明文出站配置；排除外部 ECH/DNS、真实 TUN/WFP 设备、存储 live tests 和依赖 geodata 下载的测试。仅对必要路径做编译检查，不运行全仓场景回归或部署。
- 证据目录：`/tmp/xray-sync-20261006-7da5dae6-hdgrqrjh`，包含原始补丁、文件哈希和测试日志。

- [x] 核验官方目标、工作区与远端，预判冲突并备份现有改动
- [x] 在隔离 worktree 合流并复核本地定制的兼容性
- [x] 完成受影响模块和本地功能的聚焦验证，记录兼容变化与限制
- [x] 创建合并提交，快进本地 main，核验原有改动并清理临时 worktree

### 交付结果

- 合并提交：`c8ab38b9ba270fa48e39627a3cc73ce5b297e7ce`，父提交为本地 `b5ac640c` 和官方 `7da5dae6`；本地 `main` 已通过 `git merge --ff-only` 快进，上游目标已验证为祖先。
- 完成前重新核验官方 `main` 仍为 `7da5dae6502b787fc6d903863e9a6c5043d107a2`；远端 `origin/main` 仍为 `b5ac640c`，本地领先 21 个提交（20 个上游提交和 1 个合并提交），本轮未推送。
- 快进后逐文件核验：除同步记录外，所有 tracked 文件与已测试的隔离 worktree 字节一致；原有三个配置文件的 SHA-256 和完整补丁均未改变，原有 todo 内容完整保留。四个原有修改文件仍未提交，`.codegraph/` 仍未跟踪。
- 临时 worktree 与同步分支已清理，原始备份、测试与验收证据留在上述 `/tmp` 证据目录；验收摘要为 `acceptance.log`。

### 合流与兼容处理

- 隔离目录：`/tmp/xray-core-upstream-sync-20261006-7da5dae6`，分支 `sync/upstream-20261006-7da5dae6`。自动合并无冲突；复核两个共同修改文件，上游 PacketConnWrapper 迁移与本地 OutboundQuality、fresh probe、下载连接 reporter 继承及连接关闭逻辑同时保留。
- 上游改为仅在配置 TCP/UDP mask 时初始化 FinalMask。本地 H3 测试原先假定它无条件存在：同步前同一用例通过，合并后失败于旧断言。仅适配 `quality_test.go`，复用完整的 H3 握手、HTTP 204、时延、连接统计与关闭事件断言，分别覆盖直连和空 noise mask 路径；不更改生产质量逻辑。
- 除 98 个上游文件外，仅修改本地 H3 回归测试，共 99 个文件；`go.mod` / `go.sum` 与上游及同步前一致，未下载依赖。
- 配置兼容变化：XDNS 的 `domains` / `resolvers` 从字符串数组变为对象数组，分别使用 `names` / `addrs` 字段；Linux TUN 的 `autoSystemDNS` 更名为 `autoSystemDnsToGateway`，启用时要求 `gateway`。使用这些配置时需同步迁移；本次未修改运行中配置或部署。
- 上游还包含 Noise `exp`、SS2022 修复、WireGuard 启动竞争/ICMP/空闲 UDP 内存修复、Windows TUN WFP 防泄漏与禁用 IPv6 支持、geodata 优化、gRPC 重拨上下文修复、Mux 分配/关闭竞争修复、QUIC 嗅探及 HTTPUpgrade 握手头更新。

### 验证记录

环境：Linux amd64、Go 1.27.1；以下 Go 命令均使用 `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local` 和 `-mod=readonly`，普通及 race 测试使用 `-count=1`。

- 上游受影响模块通过：`go test -mod=readonly -p=4 -count=1 -timeout=180s ./transport/internet/finalmask/... ./proxy/shadowsocks_2022 ./proxy/tun ./proxy/wireguard ./transport/internet/httpupgrade ./transport/internet/grpc/... ./common/mux ./common/protocol/quic ./features/dns/localdns ./proxy/freedom ./proxy/masque ./transport/internet/masque/...`。`[no test files]` 仅代表编译通过；TUN DNS 使用命令替身和未启动实例，不操作真实设备或系统 DNS。
- 配置回归通过：`go test -mod=readonly -p=4 -count=1 -timeout=180s ./infra/conf -run 'Test(OutboundWithoutTransportSecurity|Blackhole|TLSConfig|SplitHTTP|HeaderCustom|Noise|XMC|Masque|VLess|HTTPServer|Socket|Socks|Routing|Router|Config_Override|XrayConfig|Tun|WireGuard)'`，包含原有未提交的明文出站 32 组合测试。
- 本地功能通过：`go test -mod=readonly -p=4 -count=1 -timeout=180s ./transport/internet/splithttp ./proxy/blackhole ./transport/internet/reality ./app/log`。
- geodata 通过：`go test -mod=readonly -p=4 -count=1 -timeout=180s ./common/geodata -run '^Test(CompactDomainMatcher_PreservesCustomRuleIndices|MphDomainMatcher_MatchReturnsDetachedSlice|DecodeSiteUnusualEncodings|LoadSite.*)$'`，以及 `./common/geodata/strmatcher` 全部本地测试。真实 geosite/geoip 文件相关用例未运行。
- H3 质量 race 通过：`go test -mod=readonly -race -p=4 -count=1 -timeout=120s ./transport/internet/splithttp -run '^TestQUICQuality'`，直连和 FinalMask 两个生命周期子用例均通过。
- Champion/reload race 通过：`go test -mod=readonly -race -p=4 -count=1 -timeout=180s ./app/router -run 'Test(Champion|BalancingRuleBuildChampion|RouterChampion|ReloadRules|RoundRobinStrategy|RandomStrategy|LeastPingStrategy|LeastLoadStrategy|SimpleRouter|RoutingRule)'`。
- 运行时反馈 race 通过：`go test -mod=readonly -race -p=4 -count=1 -timeout=120s ./app/observatory/... ./app/metrics ./common/mux ./proxy/wireguard`，以及同参数 `./app/proxyman/outbound -run '^Test(Interfaces|Outbound|RelayAware)'`。
- DNS 排除逻辑通过：`go test -mod=readonly -count=1 -timeout=60s ./transport/internet -run '^TestSkipDNSServers$'`；主程序/API/场景包仅编译通过：`go test -mod=readonly -p=4 -run '^$' ./main ./main/commands/all/api ./testing/scenarios`。
- 仓库格式检查通过：`go run -mod=readonly ./infra/vformat/main.go -mode check -pwd ./`；`git diff --cached --check` 通过。

### 已确认的验证限制

- CI protobuf 版本头一致性检查未通过：`app/router/config.pb.go` 标注 `protoc v3.21.12`，其余参照文件为 `v6.33.5`。已对照基线 `b5ac640c`，该文件逐字节未变，属于已有生成器版本不一致；不伪改 generated 文件头。证据：`protobuf-baseline.log`。
- 本次仅声明上述聚焦 race 通过，未重跑历史记录中的 `Test_ListenXHAndDial_QUIC`、`TestTagsCache` race 或 `TestSimpleBalancer` 已知基线失败；未运行全仓场景、外部 ECH/DNS、真实存储或跨平台设备测试。
- 同步记录留在原有未提交的 `tasks/todo.md` 中，避免把此前任务的记录和配置改动混入本次合并提交。

## 2026-09-29 移除出站明文连接的地址限制

- [x] 核验工作区、分支及远端，定位 VLESS/Trojan 的共同限制及调用方
- [x] 用聚焦回归测试复现公网地址被拒绝的行为
- [x] 删除按公网/私网地址强制加密的校验，保持配置和协议必要校验
- [x] 检查其他类似限制，记录真实拦截、弃用提示和协议约束
- [x] 运行受影响配置路径的本地测试并审阅最终差异

影响文件：`infra/conf/xray.go`、`infra/conf/vless.go`、`infra/conf/xray_test.go`、`tasks/todo.md`。

完成标准：VLESS `encryption: "none"` 和无 TLS 的 Trojan 出站可使用公网 IP/域名；新旧 VLESS 配置格式均有回归覆盖；报告其他限制的用途与状态。

验证范围：新增用例先验证旧代码失败，再运行 `infra/conf` 中出入站构建、VLESS、Trojan、传输配置及既有 `allowInsecure` 的聚焦测试；执行格式检查和 `git diff --check`。仅使用已有本地依赖，不访问生产服务。

### 实施与验证结果

- 删除 `requiresTransportSecurity`、`validateOutboundTransportSecurity` 及唯一调用入口，同时删除旧 VLESS 配置专为该校验回填 `Address` / `Encryption` 的代码；生产代码共删除 41 行，无新增配置开关。
- 新增 `TestOutboundWithoutTransportSecurity`：覆盖 VLESS/Trojan 各两种配置格式、公网 IPv4/IPv6/域名及私网 IPv4、省略传输配置或显式 `security: "none"`，共 32 个组合；同时断言未自动启用传输加密。
- 修改前执行新增测试，24 个公网组合均因目标报错失败；修改后 32 个组合全部通过。
- 验证命令：`GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local timeout 180s go test -mod=readonly ./infra/conf -run '^(TestOutboundWithoutTransportSecurity|TestXrayConfig|TestVLessOutbound|TestVLessInbound|TestMuxConfig_Build|TestTLSConfigAllowInsecure|TestSocketConfig|TestSplitHTTPConfigDefaultXmux)$' -count=1`，结果 `ok`；已对修改的 Go 文件执行 `gofmt`，`git diff --check` 通过。
- 本轮仅修改本地源码和测试；未提交、推送、构建发布二进制或部署。

### 其他限制检查

- `allowInsecure`：本分支已保留配置和运行时语义，既有回归测试通过。
- UDP/443：Mux 默认 `xudpProxyUDP443: "reject"`，可配置为 `"allow"` 或 `"skip"`；Vision 默认拒绝 UDP/443，可使用 `xtls-rprx-vision-udp443`。本轮保留这些已有的可配置策略。
- 弃用提示：VMess、Trojan、Shadowsocks、WebSocket、gRPC、HTTPUpgrade 仍会输出 warning，但这些提示不会阻止启动；REALITY 非 443 监听也仅输出 warning。
- 旧配置入口：`legacy reverse`、出站 `proxySettings`、全局 `transport` 仍会返回错误；其中旧 reverse 的构建代码和 `app/reverse` 仍存在。另有旧 HTTP/QUIC transport、Legacy XTLS、Trojan Flow 入口拒绝；恢复这些功能涉及独立兼容范围，本轮仅记录。
- 实现约束：Vision TCP 路径依赖 TLS/REALITY 或 VLESS Encryption 的连接结构；REALITY 仅支持 RAW/XHTTP/gRPC；当前 MASQUE 实现要求 TLS。保留这些约束；纯明文 VLESS 使用空 `flow` 和 `encryption: "none"`。

## 2026-07-28 跟进上游 `5ca6f4b7` / `v26.7.28`

### 实施状态

- [x] 刷新 `origin/main` 与官方 `XTLS/Xray-core` `main` 引用
- [x] 核对工作区、目标提交、分叉状态和上游变更范围
- [x] 用 `git merge-tree` 预判冲突及配置文件拆分风险
- [x] 等待用户确认本方案及下列本地验证范围
- [x] 在隔离 worktree 中创建 `sync/upstream-20260728-v26728` 并合入 `upstream-temp/main`
- [x] 处理 `infra/conf/transport_internet.go` 冲突，采用上游拆分结构并迁移本地配置语义
- [x] 复核自动合并的四个本地/上游交叉文件
- [x] 增加一个聚焦回归测试并运行已授权的定向验证
- [x] 验证通过后将主工作树 `main` 快进到同步分支
- [x] 在主工作树复验、更新 Review 小结并清理临时 worktree/分支/ref

### 合流前证据与方案

- 合流前 `main`/`origin/main` 均为 `a4827c1cb867609658fcd3216a6bb7d17c137b93`，tracked 工作区干净；忽略项 `.codex-remote/`、`DEBUG.md`、测试证书和 `patches/` 保持不动。
- 官方目标为 `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，精确标签 `v26.7.28`；merge-base 为 `45cf2898ab12e97a55dd8f1f3d78d903340bdc9e`，合流前双方独有提交数为 `26 / 35`。
- 上游从基线起改动 102 个文件。双方共同修改 5 个文件；预测合并仅在 `infra/conf/transport_internet.go` 出现文本冲突，其他 4 个为 `app/dispatcher/default.go`、`app/proxyman/outbound/handler.go`、`main/run.go`、`transport/internet/tls/config.go`。
- 冲突解决采用上游 `infra/conf/transport_internet.go` 的拆分后结构，不保留旧文件中已迁出的整段实现；将本地 TLS `allowInsecure` Build 语义迁移到新 `infra/conf/transport_security.go`，将 XHTTP/XMux 默认 `maxConcurrency=8..16`、`hMaxReusableSecs=2400..3200` 迁移到新 `infra/conf/transport_method.go`，其余采用上游 `v26.7.28` 实现。
- 自动合并的 4 个交叉文件逐项审阅，确保 stats API、root `env` 配置和 TLS CA pin/cipher suite 上游变化与本地 observatory/reload/`allowInsecure` 逻辑同时成立。
- 合流在 `/tmp/xray-core-upstream-sync-20260728-v26728` 隔离 worktree 完成；验证通过后主工作树仅执行 `git merge --ff-only sync/upstream-20260728-v26728`。本轮不 push，不修改 ignored 的 `patches/` 归档文件。

### 验证授权

- 用户确认前仅完成只读核验、远端 fetch 和本计划文档更新；merge、冲突处理、目标代码修改和测试均在确认本章节后执行。
- 用户确认本方案即授权：创建/删除上述临时 worktree、创建/删除同步分支、执行一次 `--no-ff` 本地 merge、解决已列冲突、增加一个聚焦测试、运行“建议验证”中的本地命令，以及验证通过后对当前 `main` 执行一次 `--ff-only`。
- 不包含：`push`、远端分支/标签变更、生产部署/运行态验证、全仓 `go test ./...`、重写 ignored 的 `patches/` 补丁归档；这些动作如确有需要再单独确认。

### 建议验证

- 在 `infra/conf/transport_test.go` 增加 `TestSplitHTTPConfigDefaultXmux`，直接断言默认 `maxConcurrency=8..16`、`maxConnections=0..0`、`hMaxReusableSecs=2400..3200`；既有 `TestTLSConfigAllowInsecure` 继续同时断言配置层和 runtime `InsecureSkipVerify`。
- `timeout 180s go test ./infra/conf -run 'TestTLSConfigAllowInsecure|TestSplitHTTPConfigDefaultXmux|TestRouterConfigChampionStrategy|TestHeaderCustom' -count=1`
- `timeout 180s go test ./app/dispatcher ./app/proxyman/outbound ./app/stats ./core ./main -count=1`
- `timeout 180s go test ./app/router -run 'TestChampion|TestBalancingRuleBuildChampion' -count=1`
- `timeout 180s go test ./app/observatory ./app/observatory/burst ./app/router/command -count=1`
- `timeout 180s go test ./transport/internet/splithttp ./transport/internet/finalmask/xmc -count=1`
- `timeout 180s go test ./transport/internet/tls -run 'TestCalculateCertHash|TestVerifyPeerLeafCert|TestVerifyPeerCACert|TestCertificateIssuing|TestExpiredCertificate|TestInsecureCertificates' -count=1`
- `timeout 180s go test ./proxy/http ./proxy/socks ./app/reverse ./transport/internet/reality ./proxy/blackhole -count=1`
- `timeout 180s go test ./proxy/freedom ./proxy/tun ./proxy/wireguard ./common/net -count=1`
- `gofmt` 仅格式化本轮手工编辑的 Go 文件；末尾运行 `git diff --check`、关键补丁符号检查和主工作树核心复验。

### 预计影响文件

- 官方 merge：上游 `45cf2898..5ca6f4b7` 涉及的 102 个文件，内容保持官方提交边界。
- 手工冲突/语义迁移：`infra/conf/transport_internet.go`、`infra/conf/transport_security.go`、`infra/conf/transport_method.go`。
- 聚焦回归：`infra/conf/transport_test.go`。
- 自动合并重点复核：`app/dispatcher/default.go`、`app/proxyman/outbound/handler.go`、`main/run.go`、`transport/internet/tls/config.go`。
- 任务记录：`tasks/todo.md`。

### Review 小结

- 本轮从本地 `a4827c1cb867609658fcd3216a6bb7d17c137b93` 合流官方 `XTLS/Xray-core` `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，目标版本为 `v26.7.28`，生成双亲 merge commit `aefeeb79b93ecfdfca8dfe3dae5eab20a186a8a9`，标题为 `merge(upstream): 合入 XTLS/Xray-core v26.7.28`。
- 真实合流与预判一致，唯一文本冲突为 `infra/conf/transport_internet.go`。解决时采用上游拆分后的文件，不保留会产生重复定义的旧实现；TLS `allowInsecure` Build 语义迁移到 `infra/conf/transport_security.go`，XHTTP/XMux 默认 `maxConcurrency=8~16`、`hMaxReusableSecs=2400~3200` 迁移到 `infra/conf/transport_method.go`。
- 新增 `infra/conf/transport_test.go::TestSplitHTTPConfigDefaultXmux`，断言本地 XMux 默认范围和 `maxConnections=0~0`；既有 `TestTLSConfigAllowInsecure` 继续同时覆盖配置层 `AllowInsecure` 与 runtime `InsecureSkipVerify`。
- 自动合并的 `app/dispatcher/default.go`、`app/proxyman/outbound/handler.go`、`main/run.go`、`transport/internet/tls/config.go` 已按两个父提交复核：本地 observatory/relay feedback/reload/PID/`allowInsecure` 保留，上游 stats manager API、root `env` 说明、CA pin serverName 校验和 unsafe cipher suite 支持同时接纳。
- 本地关键补丁签名复核通过：`champion` strategy、standard/burst `ReportOutboundSignal`、routing `ReloadRules`、XHTTP `GenerateSessionID`、VLESS reverse、REALITY `mldsaKeyCache`、blackhole `HealthResponse` 均仍存在；`allow_insecure` proto/generated/runtime 全链路完整。
- 隔离 worktree 的计划内验证全部通过：`infra/conf` 聚焦测试；dispatcher/proxyman/stats/core/main；router champion；observatory/burst/router-command；splithttp/XMC；TLS 本地证书校验子集；HTTP/SOCKS/reverse/REALITY/blackhole；freedom/TUN/WireGuard/common-net。`proxy/freedom` 与 `proxy/wireguard` 无测试文件，但 package 编译通过。
- 主工作树快进后核心复验全部通过：`infra/conf` 聚焦测试、splithttp/XMC、router champion、observatory/burst、dispatcher/proxyman/stats/core/main；`git diff --check` 无错误。
- 主工作树通过 `git merge --ff-only sync/upstream-20260728-v26728` 快进到 `aefeeb79`；临时 worktree、同步分支和 `upstream-temp/main` ref 已清理。未触碰另一个既有 prunable worktree 记录、ignored 的 `.codex-remote/`、`DEBUG.md`、测试证书或 `patches/`。
- 未执行全仓 `go test ./...`、生产运行态验证或 `push`，这些动作不在本轮授权范围内。

## 2026-06-28 跟进上游 `45cf2898` / `v26.6.27`

- [x] 拉取 `origin/main` 与官方 `XTLS/Xray-core` `main` 的最新引用
- [x] 核对当前工作区、目标提交与分叉状态
- [x] 在隔离 worktree 中从当前 `main` 创建同步分支
- [x] 将 `upstream-temp/main` 合入同步分支
- [x] 处理 `infra/conf/transport_internet.go` 冲突并保留本地 `allowInsecure`、`champion`、observatory、reload、HTTP/XHTTP/SOCKS、VLESS reverse、REALITY、blackhole patch
- [x] 运行受影响范围的最小充分验证
- [x] 验证通过后，将主工作树 `main` 快进到已验证同步分支
- [x] 清理临时 worktree、同步分支与临时引用
- [x] 补充本轮 Review 小结

### Review 小结

- 本轮从本地 `4ac63fbc` 合流官方 `XTLS/Xray-core` `45cf2898ab12e97a55dd8f1f3d78d903340bdc9e`，目标版本为 `v26.6.27`，生成本地 merge commit `b9851659`，标题为 `merge(upstream): 合入 XTLS/Xray-core v26.6.27`。
- 合流在隔离 worktree `/tmp/xray-core-upstream-sync-20260628` 中完成；主工作树随后通过 `git merge --ff-only sync/upstream-20260628` 快进到已验证提交，并已清理同步 worktree、同步分支与 `upstream-temp/main` 临时引用。
- 本轮唯一手工冲突在 `infra/conf/transport_internet.go` 的 XHTTP/XMux 默认值。上游新增默认 `maxConnections = 6`，本地 `patches/02_transport_http_xhttp.patch` 明确保留 `maxConcurrency = 8~16` 与 `hMaxReusableSecs = 2400~3200`，因此按“保持自用 patch 可用”保留本地 XHTTP/XMux 调优，同时接纳上游其他变更。
- 上游本轮主要覆盖 metrics 生命周期与实例隔离、TUN 统计与跨平台处理、WireGuard 动态用户管理、Hysteria v2 配置简化、XHTTP upload queue 重构、geodata 下载 HTTPS/uTLS 调整，以及依赖 `github.com/cloudflare/circl v1.6.4`。
- 本地关键 patch 复核通过：TLS `allowInsecure` 配置与 runtime `InsecureSkipVerify` 语义仍存在；`champion` strategy、observatory runtime feedback、routing reload、HTTP/XHTTP/SOCKS、VLESS reverse、REALITY key cache、blackhole health response 均保留。
- 隔离 worktree 定向验证已通过：`go test ./infra/conf -run 'TestTLSConfigAllowInsecure|TestRouterConfigChampionStrategy|TestHeaderCustom'`、`go test ./transport/internet/splithttp`、`go test ./app/router -run 'TestChampion|TestBalancingRuleBuildChampion'`、`go test ./app/observatory ./app/observatory/burst`、`go test ./app/metrics ./proxy/tun`、`go test ./proxy/http ./proxy/socks ./app/reverse ./transport/internet/reality ./proxy/blackhole`、`go test ./app/proxyman/outbound ./app/router/command ./main ./core`、`go test ./proxy/hysteria ./transport/internet/hysteria ./proxy/wireguard`、`go test ./app/dns/fakedns ./proxy/dns ./proxy/freedom`、`go test ./app/geodata ./transport/internet/finalmask/...`。
- 主工作树快进后复验通过：`go test ./infra/conf -run 'TestTLSConfigAllowInsecure|TestRouterConfigChampionStrategy|TestHeaderCustom'`、`go test ./transport/internet/splithttp`、`go test ./app/router -run 'TestChampion|TestBalancingRuleBuildChampion'`、`go test ./app/observatory ./app/observatory/burst`、`go test ./app/metrics ./proxy/tun`。
- `git diff --check` 与 proto 生成头检查已通过；`core/config.pb.go`、`transport/internet/tls/config.pb.go`、`proxy/hysteria/config.pb.go`、`transport/internet/hysteria/config.pb.go`、`proxy/wireguard/config.pb.go` 头部均保持仓库生成版本 `protoc-gen-go v1.36.11`、`protoc v6.33.5`。

## 2026-06-23 跟进上游 `b99c3e56` / `v26.6.22`

- [x] 拉取 `origin/main` 与官方 `XTLS/Xray-core` `main` 的最新引用
- [x] 核对当前工作区、目标提交与分叉状态
- [x] 在隔离 worktree 中从当前 `main` 创建同步分支
- [x] 将 `upstream-temp/main` 合入同步分支
- [x] 处理冲突并保留本地 `allowInsecure`、`champion`、observatory、reload、HTTP/XHTTP/SOCKS、VLESS reverse、REALITY、blackhole patch
- [x] 运行受影响范围的最小充分验证
- [x] 验证通过后，将主工作树 `main` 快进到已验证同步分支
- [x] 清理临时 worktree、同步分支与临时引用
- [x] 补充本轮 Review 小结

### Review 小结

- 本轮从本地 `ef9c6bd2` 合流官方 `XTLS/Xray-core` `b99c3e56574fb0317608c49dd1dd9af816db7a9e`，目标版本为 `v26.6.22`，生成本地 merge commit `c0e8818b`，标题为 `merge(upstream): 合入 XTLS/Xray-core v26.6.22`。
- 合流在隔离 worktree `/tmp/xray-core-upstream-sync-20260623` 中完成；本次 `ort` 自动合并无手工冲突，随后主工作树通过 `git merge --ff-only sync/upstream-20260623` 快进到已验证提交，并已清理同步 worktree、同步分支与 `upstream-temp/main` 临时引用。
- 上游本轮主要覆盖版本号、`pion/stun/v3` 依赖更新、Linux TUN `XRAY_TUN_FD` 支持、fragment finalmask `lengths` / `delays`、以及 XHTTP server 在 `xPaddingObfsMode` 下的 `scStreamUpServerSecs` 处理。
- 本地关键 patch 复核通过：TLS `allowInsecure` 配置与 runtime `InsecureSkipVerify` 语义仍存在；`champion` strategy、observatory runtime feedback、routing reload、HTTP/XHTTP/SOCKS、VLESS reverse、REALITY key cache、blackhole health response 均保留。
- 隔离 worktree 定向验证已通过：`go test ./infra/conf -run 'TestTLSConfigAllowInsecure|TestRouterConfigChampionStrategy|TestHeaderCustom'`、`go test ./transport/internet/splithttp ./transport/internet/finalmask/fragment`、`go test ./app/router -run 'TestChampion|TestBalancingRuleBuildChampion'`、`go test ./app/observatory ./app/observatory/burst`、`go test ./proxy/http ./proxy/socks ./app/reverse ./transport/internet/reality ./proxy/blackhole`、`go test ./app/proxyman/outbound ./app/router/command ./main`、`go test ./core ./proxy/tun ./transport/internet/finalmask/...`、`go test ./app/dns/fakedns`、`go test ./proxy/dns ./proxy/freedom`。
- 主工作树快进后复验通过：`go test ./infra/conf -run 'TestTLSConfigAllowInsecure|TestRouterConfigChampionStrategy|TestHeaderCustom'`、`go test ./app/router -run 'TestChampion|TestBalancingRuleBuildChampion'`、`go test ./app/observatory ./app/observatory/burst`、`go test ./transport/internet/splithttp ./transport/internet/finalmask/fragment`。
- `git diff --check` 与 proto 生成头检查已通过；`core/config.pb.go`、`transport/internet/tls/config.pb.go`、`transport/internet/finalmask/fragment/config.pb.go` 头部均保持仓库生成版本 `protoc-gen-go v1.36.11`、`protoc v6.33.5`。

## 2026-06-20 跟进上游 `be8009c6` / `v26.6.1-24-gbe8009c6`

- [x] 拉取 `origin/main` 与官方 `XTLS/Xray-core` `main` 的最新引用
- [x] 核对当前工作区、目标提交与分叉状态
- [x] 在隔离 worktree 中从当前 `main` 创建同步分支
- [x] 将 `upstream-temp/main` 合入同步分支
- [x] 处理 `infra/conf/router_strategy.go`、`infra/conf/transport_internet.go`、`transport/internet/splithttp/config.go` 冲突
- [x] 保留并复核本地 `allowInsecure`、`champion`、observatory、reload、HTTP/XHTTP/SOCKS、VLESS reverse、REALITY、blackhole patch
- [x] 运行受影响范围的最小充分验证
- [x] 验证通过后，将主工作树 `main` 快进到已验证同步分支
- [x] 清理临时 worktree、同步分支与临时引用
- [x] 补充本轮 Review 小结

### Review 小结

- 本轮从本地 `d4016a26` 合流官方 `XTLS/Xray-core` `be8009c62509322682299bfbe969a62cee03f4d5`，生成本地 merge commit `e1953c23`，标题为 `merge(upstream): 合入 XTLS/Xray-core be8009c6`。
- 合流在隔离 worktree `/tmp/xray-core-upstream-sync-20260620` 中完成；主工作树随后通过 `git merge --ff-only sync/upstream-20260620` 快进到已验证提交，并已清理同步 worktree、同步分支与 `upstream-temp/main` 临时引用。
- 手工冲突集中在 `infra/conf/router_strategy.go`、`infra/conf/transport_internet.go`、`transport/internet/splithttp/config.go`；处理时采用上游新结构，同时保留本地 `champion` strategy、TLS `allowInsecure` 配置入口和 XHTTP session ID 相关新字段。
- 上游本轮移除了 runtime `tls.Config.AllowInsecure` 字段；已在 `transport/internet/tls/config.proto` 和生成文件中恢复 `allow_insecure = 1`，并在 `GetTLSConfig` 中恢复 `InsecureSkipVerify` 运行态语义，避免旧自用配置只通过解析但运行态失效。
- 适配了上游 API 变化：`app/router/observatory_overlay_test.go` 跟随 `LeastLoadStrategy.getNodes` 新签名；`app/observatory/burst/burstobserver_test.go` 为 `NewHealthPing` 传入 `context.Background()`，避免上游 `context.WithCancel(ctx)` 对 nil parent panic。
- 定向验证已通过：`go test ./transport/internet/splithttp`、`go test ./infra/conf -run 'TestTLSConfigAllowInsecure|TestRouterConfigChampionStrategy|TestHeaderCustom'`、`go test ./transport/internet/tls -run 'TestPinned|TestTLSConfigAllowInsecure'`、`go test ./app/router -run 'TestChampion|TestBalancingRuleBuildChampion'`、`go test ./app/observatory ./app/observatory/burst`、`go test ./proxy/http ./proxy/socks ./app/reverse ./transport/internet/reality ./proxy/blackhole`、`go test ./app/proxyman/outbound ./app/router/command ./main`、`go test ./app/dns/fakedns`、`go test ./app/dns` 本地非 TCP 外部 DNS 子集、`go test ./proxy/dns ./proxy/freedom ./transport/internet/finalmask/...`。
- `git diff --check` 与 proto 生成头检查已通过；`transport/internet/tls/config.pb.go` 头部继续与仓库生成版本保持 `protoc-gen-go v1.36.11`、`protoc v6.33.5`。
- 已知限制：全量 `go test ./app/dns ./proxy/dns ./proxy/freedom ./transport/internet/finalmask/...` 中 `app/dns::TestTCPLocalNameServer` 访问外部 `8.8.8.8:53` 时返回 `EOF`，属于当前网络环境下的外部 TCP DNS 依赖失败；本轮保留失败证据，并用不依赖该外部 TCP DNS 的 DNS 子集完成回归验证。

- [x] 只读核对 `patches/01_core_runtime_observability_reload.patch` 与当前 `HEAD` 的失配位置
- [x] 在隔离 worktree 中迁移 01 patch 到当前 `HEAD`
- [x] 修正 `app/dispatcher/default.go` 与 `main/run.go` 等失配点
- [x] 验证 01 patch 可重新 `git apply --check`
- [x] 运行 01 patch 的最小充分测试与编译校验
- [x] 回写 `patches/01_core_runtime_observability_reload.patch`
- [x] 在隔离 worktree 中顺序应用 `01~05`，定位 `02~05` 的实际失配与回归问题
- [x] 修正 `02_transport_http_xhttp.patch`
- [x] 修正 `03_proxy_vless_reverse.patch`
- [x] 修正 `04_security_reality_rand_cache.patch`
- [x] 修正 `05_feature_healthcheck_blackhole.patch`
- [x] 验证 `01~05` 顺序 apply 与定向测试全部通过


- [x] 为 observatory 增加运行时业务成功/失败覆盖层
- [x] 在 dispatcher 与 outbound 路径接入链路级业务事件上报
- [x] 为 standard observatory、burst observatory 与 router 策略补回归测试
- [x] 回写 `patches/01_core_runtime_observability_reload.patch` 并顺序校验 `01~05`

- [x] 修复 `app/router/router.go::ReloadRules` 在 replace 模式遗漏 `domainStrategy` 刷新
- [x] 为 routing reload 的 `domainStrategy` 热更新补回归测试
- [x] 回写 `patches/01_core_runtime_observability_reload.patch` 的 routing reload 修复 hunk

## Review 小结

- `patches/01~05` 已全部按当前 `HEAD` 重新整理并回写。
- 最终顺序校验结果：在干净 worktree 中 `01 -> 02 -> 03 -> 04 -> 05` 的 `git apply --check` 与实际 apply 全部通过。
- 新增的最小回归保护：`app/reverse/bridge_test.go`、`transport/internet/reality/reality_test.go`，以及 05 patch 对应的 `health` 测试补齐。
- 定向验证已通过：`common/log`、`app/router` champion、`app/router/command` reload 提取、`main` reload scope、`proxy/http`、`proxy/socks`、`app/reverse`、`transport/internet/reality`、`proxy/blackhole`、`infra/conf`。
- 已知非本轮新增问题仍保留：全量 `go test ./app/router` 依旧依赖仓库外部资源 `../../resources/geosite.dat`，因此本轮继续采用与补丁直接相关的定向测试口径。
- 2026-04-18：在隔离树为 observatory 增加运行时业务成功/失败覆盖层；dispatcher 通过 session 事件把真实拨号、mux 与 relay 建立期失败回写 observatory，业务成功可恢复，网站自身业务失败保持原语义。
- 新增回归测试覆盖 dispatcher 事件上报、standard/burst observatory overlay、router 各 observatory 策略过滤 dead 节点，以及 relay 首包成功检测。
- 2026-04-18：按用户确认只修复 `reload routing` 遗漏 `domainStrategy` 热更新；`app/router/router.go::ReloadRules` 的 replace 分支现已同步刷新 `r.domainStrategy`，并新增 `app/router/reload_rules_test.go` 覆盖 replace 与 append 两条语义。
- 2026-04-18：合入上游 `XTLS/Xray-core#5971`；`common/geodata/ip_matcher.go::(*IPSetFactory).createFrom` 现已区分空地址族与 `/0` 全量 CIDR，`common/geodata/ip_matcher_test.go` 新增 `TestIPMatcherFullCIDR4` 与 `TestIPMatcherFullCIDR6` 回归覆盖；定向 `go test` 子集通过，`./common/geodata` 全量用例继续依赖仓库外部 `geoip/geosite` 资源文件。

## 2026-04-18 fork 提交整理

- [x] 核对当前工作区改动与 fork 远端状态
- [x] 按 `01~05` 主题拆分详细中文 commit
- [x] 落盘本轮改动说明 md 文件
- [x] 处理本地维护文件的忽略规则并清理工作区
- [x] 推送整理后的提交到 fork
- [x] 确认 `patches/` 继续保持本地维护，不纳入 fork 分支
- [x] 回退误入库的 `patches/` 目录提交

## 2026-04-18 合入上游 PR 5971

- [x] 核对当前分支、remote、merge-base 与 PR 5971 提交边界
- [x] 评估 PR 5971 与本地 geodata 文件的冲突风险
- [x] 合入 PR 5971 到当前 main
- [x] 运行 geodata 受影响范围最小充分验证

## 2026-04-21 champion 抗抖动优化

- [x] 为 champion 增加可配置的抗抖动 strategy settings
- [x] 在 champion 选主中引入 health ping 抖动惩罚与更保守的 preferred 回切
- [x] 为 observatory 运行时反馈覆盖层增加失败/恢复抑抖
- [x] 补齐 champion 与 observatory 的定向回归测试
- [x] 完成最小充分验证并补充 review 小结

### Review 小结

- `champion` 现已支持独立 `strategy_settings`：`candidateObservationCount`、`preferredObservationCount`、`healthPingJitterScale`、`preferredMaxDelayGap`。
- `app/router/strategy_champion.go` 现按“不同观测快照上的连续胜场”累计晋级与回切，避免同一份 observatory 结果被高并发请求重复记分。
- `app/router/strategy_champion_support.go` 新增基于 `health_ping.average/deviation/fail` 的综合评分，抖动大、失败率高的线路会被自动惩罚。
- `app/observatory/runtime_feedback.go` 现采用冷启动首个成功即 up、稳定期 2 次失败判 down、down 后 7 次成功恢复的抑抖语义；standard 与 burst observatory 均已接入。
- 定向验证已通过：`timeout 60s go test ./app/router -run 'TestChampion|TestBalancingRuleBuildChampion'`、`timeout 60s go test ./app/observatory ./app/observatory/burst ./infra/conf`。
- 已知限制保持不变：`go test ./app/router` 全量仍受 `../../resources/geosite.dat` 缺失影响，因此本轮继续采用与 champion 变更直接相关的定向测试口径。

## 2026-04-21 champion review finding 修复

- [x] 复现并确认 runtime feedback failure streak 跨新探测累积
- [x] 修复 overlay 在较新 base probe 和 health ping 到达后的状态重置
- [x] 修复 champion partial settings 默认值合并语义
- [x] 补充 observatory 与 champion partial settings 回归测试
- [x] 运行 review 后的最小充分验证并补充结论

### Review 小结

- `app/observatory/runtime_feedback.go` 现已在较新的 base probe / health ping 覆盖旧 overlay 时重置运行时 streak，单次新失败从新的探测周期重新计数。
- `app/observatory/burst/burstobserver.go::ReportOutboundSignal` 现已把 `LastUpdateUnixNano` 传给 overlay，健康探测与业务反馈的新旧比较保持纳秒级精度。
- `app/router/strategy_champion_support.go::ChampionSettings.normalized` 现已把 `HealthPingJitterScale <= 0` 统一收口为默认值，partial settings 不会静默冲掉抖动惩罚。
- 新增回归测试覆盖 standard observer、burst observer 与 champion partial settings 三条 review 路径。
- 定向验证已通过：`timeout 60s go test ./app/router -run 'TestChampion|TestBalancingRuleBuildChampion'`、`timeout 60s go test ./app/observatory ./app/observatory/burst ./infra/conf`。

## 2026-04-23 observatory 未监控 tag 严格忽略 runtime feedback

- [x] 复核 standard / burst observatory 的 runtime feedback 入口与监控集合边界
- [x] 为未纳入 subject selector 的 tag 增加严格忽略逻辑
- [x] 补充 standard / burst observatory 对未监控 tag 忽略与监控内 tag 保留的回归测试
- [x] 运行 observatory 相关最小充分验证

### Review 小结

- `app/observatory/observer.go::(*Observer).ReportOutboundSignal` 与 `app/observatory/burst/burstobserver.go::(*Observer).ReportOutboundSignal` 现已先校验 tag 是否属于当前 `subject_selector` 命中的监控集合；未监控 tag 的业务成功/失败反馈会被直接忽略，不再 synthesize 回 `ObservationResult`。
- standard / burst observatory 当前会在每次 runtime feedback 到达时按最新 selector 快照刷新 `monitored`，不再只在空集合时刷新；因此动态新增的监控 tag 可立即接收反馈，已移除 tag 也会立即被拒绝。
- 新增回归测试覆盖三条边界：未监控 tag 必须忽略、监控内但尚未形成 base status 的 tag 仍可接收 runtime feedback、以及 `subject_selector` 命中集合在非空缓存状态下继续变化时也会被立即刷新。
- 定向验证已通过：`timeout 60s go test ./app/observatory ./app/observatory/burst -count=1`、`timeout 60s go test ./app/router -run "TestChampion|TestBalancingRuleBuildChampion" -count=1`。
- 额外尝试过 `timeout 60s go test ./app/router -run "TestChampion|TestBalancingRuleBuildChampion|TestSimpleBalancer" -count=1`；其中 `TestSimpleBalancer` 仍因测试上下文未注入 core instance 在当前仓库基线下失败，与本轮 observatory 改动无直接关系，因此未纳入本次验收口径。

## 2026-04-24 champion 默认首选擂主可配置

- [x] 为 champion 增加 `preferredTag` 配置字段并接通配置链路
- [x] 让 observatory 与无 observatory 的默认首选逻辑都优先使用 `preferredTag`
- [x] 补充 champion 与 router 配置解析的最小回归测试
- [x] 运行受影响范围的最小充分验证

### Review 小结

- `app/router/config.proto::StrategyChampionConfig`、`infra/conf/router_strategy.go::(*strategyChampionConfig).Build` 与 `app/router/config.go::(*BalancingRule).Build` 现已接通 `preferredTag`，只写该字段时也会生成 `strategy_settings`。
- `app/router/strategy_champion_support.go::ChampionSettings.normalized` 现会裁剪 `preferredTag` 首尾空白；`(*championObservation).preferred` 优先使用命中候选集的显式 `preferredTag`，缺失时退回原有首项语义。
- `app/router/strategy_champion.go::(*ChampionStrategy).pickRoundRobinFallback` 现已在无 observatory 且当前无既有 champion，或旧 champion 已不在当前候选集时，优先从 `preferredTag` 启动首轮回退，随后继续沿候选数组顺序轮转。
- 新增回归测试覆盖四条边界：显式 `preferredTag` 的 observatory 首选语义、`preferredTag` 缺失时的旧逻辑回退、无 observatory 时从 `preferredTag` 启动 round-robin fallback，以及 stale `lastTag` 遇到新候选集时重新从 `preferredTag` 启动。
- 定向验证已通过：`timeout 60s go test ./app/router -run 'TestChampion|TestBalancingRuleBuildChampion' -count=1`、`timeout 60s go test ./infra/conf -run 'TestRouterConfigChampionStrategy' -count=1`。

## 2026-04-24 preferredMaxDelayGap 只限制向上选择

- [x] 复核 preferred 回切条件并确认 `preferredMaxDelayGap` 误伤向下选择
- [x] 将 `preferredMaxDelayGap` 收口为仅限制 preferred 更慢时的回切
- [x] 补充 preferred 回切方向语义的最小回归测试
- [x] 运行 champion 相关定向验证

### Review 小结

- `app/router/strategy_champion_support.go::(*championObservation).preferredCanReclaim` 现不再用 `abs(anchorDelay-preferredDelay)` 双向限流；只有 `preferredDelay > anchorDelay` 且上行分差超过 `preferredMaxDelayGap` 时，才会阻止 preferred 回切。
- preferred 本身更快时，`preferredMaxDelayGap` 不再成为阻断条件；这与“低延迟不该被 gap 拦住”的新语义保持一致。
- 新增回归测试覆盖两条关键边界：preferred 更快但分差很大时仍允许回切，以及 preferred 更慢且上行分差过大时继续禁止回切。
- `docs/champion.md` 已同步更新 preferred 与 `preferredMaxDelayGap` 的配置语义，避免继续按旧的绝对差规则理解 champion。
- 定向验证已通过：`timeout 60s go test ./app/router -run 'TestChampion|TestBalancingRuleBuildChampion' -count=1`。

## 2026-05-18 跟进上游 `1bdb488` / `v26.5.9`

- [x] 拉取 `origin/main` 与官方 `XTLS/Xray-core` `main` 的最新引用
- [x] 核对目标提交 `1bdb488c9ec09ea51e6899697d5b7437f3cf6eb2` 与当前分叉状态
- [x] 只读评估上游 `v26.5.9` 与本地 `main` 的合流风险
- [x] 在隔离 worktree 中从当前 `main` 创建同步分支
- [x] 将 `upstream-temp/main` 合入同步分支，保留本地 fork 定制
- [x] 处理可能出现的冲突，并保持配置重命名、DNS/finalmask 与本地 champion/observatory 改动共存
- [x] 运行受影响范围的最小充分验证
- [x] 验证通过后，将主工作树 `main` 快进到已验证同步分支
- [x] 清理临时 worktree、同步分支与临时 upstream 引用
- [x] 补充本轮 Review 小结

### Review 小结

- 本轮从本地 `d245a1eb` 合流官方 `XTLS/Xray-core` `1bdb488c9ec09ea51e6899697d5b7437f3cf6eb2`，生成本地 merge commit `718fc6aa`，标题为 `merge(upstream): 合入 XTLS/Xray-core v26.5.9`。
- 合流在隔离 worktree `/tmp/xray-core-upstream-sync-20260518-v2659` 中完成，无手工冲突；随后主工作树通过 `git merge --ff-only sync/upstream-20260518-v2659` 快进到已验证提交。
- 上游本轮主要覆盖 DNS route probe 抽取到 `common/utils`、DNS outbound / Tunnel inbound 配置字段重命名、XHTTP stream-up 内存泄漏修复、freedom `finalRules` 的 `AsIs` IPv4 偏好、XDNS finalmask dialerProxy 边界，以及版本号更新到 `v26.5.9`。
- 首次 `timeout 180s go test ./app/dns ./proxy/dns ./infra/conf -count=1` 中，`./infra/conf` 因缺少 `resources/geoip.dat` 失败；按 `tasks/lessons.md` 记录的稳定地址补齐 `geoip.dat` 与 `geosite.dat` 后，`timeout 180s go test ./infra/conf -count=1` 通过。
- 定向验证已通过：`timeout 180s go test ./app/dns ./proxy/dns ./infra/conf -count=1` 中的 `./app/dns`、`./proxy/dns` 通过，`./infra/conf` 补资源后复测通过；`timeout 180s go test ./proxy/freedom ./transport/internet/finalmask/... -count=1`、`timeout 180s go test ./transport/internet/splithttp -count=1`、`timeout 180s go test ./app/router -run 'TestChampion|TestBalancingRuleBuildChampion' -count=1`、`timeout 180s go test ./app/observatory ./app/observatory/burst -count=1`、`timeout 180s go test ./common/utils ./core ./proxy/dokodemo ./proxy/vless/inbound -count=1` 均已通过。

## 2026-09-06 Champion 综合链路质量设计

- 范围：方案访谈与文档；不修改生产代码、运行配置或既有选路行为。
- 文档：`docs/adr/0001-champion-hybrid-quality.md`、`CONTEXT.md`、`docs/glossary.md`、本计划。
- 完成标准：明确主动探测、实际业务与传输层指标的口径、归因、聚合、评分、切换、兼容和验证范围；用户未确认的决策保持 Proposed。
- 验证：当前源码调用链、依赖接口与文档内部一致性；文档修改运行 `git diff --check`，不运行生产网络实验。

- [x] 读取 `grill-with-docs` 并核实关联技能可用性，刷新当前源码与 Git 状态
- [x] 核实业务首响应、连接复用和丢包指标的可测量边界
- [x] 写入 Proposed ADR 与领域术语表，列出建议参数和验收场景
- [x] 记录用户确认的 preferred 原则：可靠性和质量优先，仅质量接近时偏好首选，恢复不单独触发回切
- [x] 根据访谈收敛影响选路行为的关键决策
- [x] 检查文档与引用，记录本轮产物和待决事项

技能说明：初次草案时没有 `Skill` 工具，也未找到两个关联技能；后续回合 `grilling` 和 `domain-modeling` 已可用，主代理完整读取技能及 CONTEXT/ADR 格式说明后继续执行。Skill 工具仍未暴露，直接读取本地说明；按技能建立设计树、批次访谈和纯领域词汇表。

前阶段结果：Proposed ADR、`CONTEXT.md` 与指标口径文档已落盘；核实 TCP_INFO 与 QUIC ConnectionStats 可用接口。访谈已确认每个 balancer 一个擂主、首版 XHTTP + H3、稳定优先的 20-30s 质量切换、preferred 的可靠性优先原则与 `max(10ms, 最佳分数 × 5%)` 接近阈值。先前的约 1% 业务试用和目标首响应设计已由下节 client/server 范围澄清取代；具体系数、周期和启用方式仍待校准与评审。未修改生产代码或配置。

前阶段检查：已核查 XHTTP 在配置层映射到 `splithttp`，H3 的 ALPN 选择与 XmuxManager 复用边界；实际 OS 留到构建/集成时核验。文档空白检查通过，未执行行为测试、生产探测或网络故障注入；后续按下节修正后的范围推进。

## 2026-09-07 Champion 复用 server 本地 healthcheck

- 范围：依据用户澄清修正设计资料；用户只关心 client/server，现有 observatory URL 已由 server 本地直接返回。
- 影响文件：`CONTEXT.md`、`docs/glossary.md`、`docs/adr/0001-champion-hybrid-quality.md`、本计划。
- 完成标准：现有 healthcheck 进入主动基线，正常流量的 QUIC 统计提供补充；移除独立 OPTIONS 心跳、业务试用配额和目标业务对照组要求；保留 preferred 与抑抖共识。
- 验证范围：只读核查本地 healthcheck 能力和探测口径，检查文档一致性及空白；不执行生产探测或 Go 行为测试。

- [x] 记录用户提供的实际部署前提，撤销“固定 URL 必经外部目标”的推断
- [x] 核查 server 本地响应和 standard/burst 探测的实际代码边界
- [x] 同步领域词汇、指标口径与 ADR，移除因错误前提而增加的设计
- [x] 检查文档并记录本轮结果

本轮结果：`HealthResponse` 可在 server 本地直接返回 HTTP 204；实际部署为本地返回由用户确认，未读取线上配置。现有 observatory healthcheck 重新作为评分基线，正常流量所在 QUIC 连接提供 RTT/loss/故障补充，keepalive 作为保活；无需独立 OPTIONS 心跳、1% 业务试用或目标对照组。探测按时间调度，不能把用户流量百分比当作心跳预算。源码另表明 standard/burst 均未校验响应状态码，已记录“HTTP 可响应”和“healthcheck 匹配”的区别，没有修改旧判定契约。

本轮验证：`git diff --check` 通过，三份新增文档分别执行 `git diff --no-index --check` 均无空白错误输出；退出 1 表示文件差异。相关本地文档链接目标存在。未运行 Go 测试、线上探测或网络故障注入，未提交或推送；`.codegraph/` 保留原状，完整设计仍为 Proposed。

## 2026-09-07 Champion 完整逻辑评审

- 范围：说明并完善完整决策流程，继续设计阶段，不修改生产代码或配置。
- 影响文件：Champion ADR、必要的指标术语及本计划。
- 完成标准：从来源、快照、资格、排序到切换提交形成可复核流程；覆盖冷启动、未知、全不可用、恢复、preferred、第三候选和并发。
- 验证范围：当前源码及已有测试契约只读核验；文档场景推演与空白检查。

- [x] 对照当前 Champion、评分与 Balancer 入口确认现状
- [x] 明确三类切换、preferred 与普通挑战的先后顺序及缺样本处理
- [x] 补充完整流程、推荐参数与具体场景到 ADR
- [x] 核查文档一致性并完成完整逻辑说明

评审结果：ADR 第 7 节已明确资格/unknown、冷启动与 fallback、全候选排名、故障接管/普通晋级/preferred 接近回切、有效桶计票、恢复及具体场景。preferred 接近但未满足普通晋级条件时不阻挡 best 晋级；没有 runtime 样本不能获得零 loss 奖励，但备用也不需要与现任相等的业务量。新快照从原始来源聚合，避免旧 overlay 的 synthetic 1ms 和旧评分失败惩罚重复进入新模型。

故障判定补充：10s 内两次失败的初值限定为同阶段连续、独立、可归因且无更新成功的完整连接尝试；大量成功中的两次偶发失败只进入失败率。较新同阶段成功可打断连续计数，但不能清空滚动失败历史。

验证记录：已只读核验 Champion/Balance 主调用与已有无观测轮询、preferred 缺失、同快照计票测试；文档场景为逻辑推演，未执行 Go 测试或实网验证。文档 Git 空白检查通过，生产代码、运行配置和提交历史未改；阈值、采样节奏与启用方式仍为待校准/评审的提案。

## 2026-09-07 Champion 丢包处理说明

- 范围：解释并补充丢包采集、评分、抑抖和方向边界；影响 ADR、指标术语与本计划，不修改代码或配置。
- [x] 只读核验锁定 quic-go 提交的 ConnectionStats、发送计数与判失逻辑
- [x] 说明控制包分母、计数回落、净差抵消、小样本与单次尖峰的限制
- [x] 补充 loss 成本算例与客户端/服务端发送判失覆盖边界
- [x] 检查本轮文档空白与结果记录

结果：协议栈已有丢包恢复，新 Champion 的 loss 输入尚未实现。仅客户端快照能提供本端发送判失压力，不能承诺精确下行或双向丢包；server 采集/反馈尚需另行设计。5% 是拟议归一化参考而非判死线；healthcheck 重发后成功仍可有 loss 成本。未安装依赖、构建或执行网络故障实验。

验证：按 GitHub Raw 精确提交只读核验公开 ConnectionStats、SentPacket 和 detectLostPackets，主代理抽查关键源码；`git diff --check` 与新增文档独立空白检查通过。文档算例仅用于解释拟议权重，未执行 Go 或实际丢包实验。

## 2026-09-07 Champion 综合质量实现

- 授权：用户明确要求按已评审方案修改；完成客户端实现、配置、文档与相关本地验证，服务端统计回传和生产部署不在范围内。
- 影响：现有 observatory 与 burst、XHTTP/H3 物理连接生命周期、outbound 内存传输配置、Champion、router 配置及聚焦测试。
- 完成标准：healthcheck 与客户端 QUIC 指标独立聚合；全候选比较、preferred 接近规则、持续证据/故障快速路径、unknown 与恢复语义完整；提供 off/shadow/select 启用入口。
- 验证：相关 package 聚焦测试、必要的并发检查和配置生成一致性；不执行生产网络实验。

- [x] 检查 Git、当前实现边界和本地构建/生成条件
- [x] 实现分来源质量快照、出站代次、连接生命周期与被动统计
- [x] 接通 standard/burst 原始 healthcheck 结果与 H3 采样
- [x] 实现 Champion 新模式、可靠性/质量比较、抑抖、故障与日志
- [x] 同步配置、生成文件、文档与聚焦回归覆盖
- [x] 执行授权范围内的验证，修复本次改动导致的问题并完成交付记录

环境与授权：Go 1.27.1；用户随后明确“允许下载并完成生成与测试”。已下载 go.mod 锁定缺失模块，临时工具目录 `/tmp/xray-champion-tools.C6zZ70` 中使用 protoc 3.21.12 与缓存源码构建的 protoc-gen-go 1.36.11，仅生成 `app/router/config.pb.go`。未新增或升级项目依赖，`go.mod` / `go.sum` 无改动。缺少 unzip 时使用 Python 标准 zipfile 解压下载产物。

实现结果：

- 新增可选质量接口和共享有界聚合器，standard/burst 记录原始 2xx healthcheck；旧 overlay 与 access log delay 保留原语义。
- XHTTP/H3 按物理连接记录握手、RTT/波动、发送端判失与关闭；处理计数回落、迟到事件、重复关闭和出站代次。handler 启动时注册，Remove 时注销质量归属，不关闭已有业务连接。
- 探测、握手和已建立传输故障分阶段累计；恢复 3 个有效周期，新握手失败后的 healthcheck 绕过 mux/xmux 建立私有连接验证，完成后释放。
- `qualityMode=off|shadow|select` 默认 off。新决策支持全候选挑战、可靠性优先、preferred 接近规则、持续证据、性能冷却、即时故障接管及 unknown；切换日志保留提交时的有效票数并区分实测指标与评分。
- 补齐 `docs/champion.md` 使用片段，ADR 改为 Accepted，指标词汇同步。首版没有业务试用、额外心跳、server 统计回传或目标首响应采集。

最终验证（均实际执行）：

- `go test -mod=readonly ./app/observatory ./app/observatory/burst ./transport/internet/splithttp -count=1 -timeout=90s`：通过。
- `go test -mod=readonly ./app/router ./infra/conf -run 'TestChampion|TestBalancingRuleBuildChampion|TestRouterConfigChampion' -count=1 -timeout=60s`：通过。
- `go test -mod=readonly ./app/proxyman/outbound ./main -run 'TestOutboundQuality|TestInterfaces|TestRelay' -count=1 -timeout=90s`：通过；main 仅完成编译，该正则无 main 测试。
- `go test -mod=readonly -race ./app/observatory ./app/observatory/burst ./app/router ./app/proxyman/outbound ./transport/internet/splithttp -run 'TestQuality|TestChampionQuality|TestOutboundQuality|TestQUICQuality' -count=1 -timeout=90s`：最终通过。
- `BenchmarkChampionQualityPick`（16 个候选、同一快照、100ms 微基准）：发现并去掉稳态重复评分分配；本次 select 从约 9697ns / 27472B / 38 allocs 降至约 47.92ns / 0B / 0 allocs，off 约 1237ns / 2144B / 10 allocs。该基准使用固定观测替身，只衡量稳态选择开销，不代表网络或全代理吞吐。
- 所有本次 Go 文件通过 gofmt 检查；在临时输出目录重生成 router protobuf，与工作区生成文件 `cmp` 一致；Git 空白检查通过。

验证边界与已知问题：

- H3 检查使用真实 loopback QUIC 握手、HTTP 204 往返、物理连接统计及正常关闭；healthcheck 来源测试将 tagged 拨号替换为本机服务，验证 raw/overlay 隔离，不冒充完整代理部署。
- 首次 H3 race 检查发现既有服务端动态证书刷新与握手读取竞争（`transport/internet/tls/config.go:90,253`）。本次测试改用固定标准 TLS 证书后质量路径通过；未修改该服务端问题，详情见 `DEBUG.md`。
- 未执行广域网丢包注入、服务端发送统计反馈、生产部署或全仓资源相关回归；客户端 loss 仍是发送端判失压力，不能解释为精确双向丢包率。系数未作生产校准。
- 热重载切回 off 后已有采样器随 observatory 实例关闭才退出；较早时延基线排除失败/loss 桶，但纯时延劣化可能逐步进入历史基线。

Git：当前 `main`、`origin/main` 无跟踪分叉，基线 `1e8e0429cfc943f481349930c5776f0005fb00b7`。所有修改留在本地工作区，未提交/推送或更改运行配置；原有 `.codegraph/` 未改动。

## 2026-09-08 Champion debug vars 状态可视化

- 目标：在现有 `/debug/vars` 的 `observatory` 之外，提供每个 balancer 的 Champion 实际擂主、质量建议、候选评分、挑战票数、冷却和 loss 摘要。
- 范围：`app/router` 只读快照、`app/metrics` JSON 输出及聚焦测试；不改变选路、采样、配置或 wire protocol。
- 完成标准：无 router/旧模式也能稳定返回空 `champion`；select/shadow 能区分实际 current 与 quality 建议；时间、unknown、loss 发送端口径可读。
- 验证范围：状态快照单测、metrics `/debug/vars` 单测、相关 race；用户已明确授权本轮提交/推送。

实现状态：已新增 `ChampionStatus` 只读快照，通过现有 metrics handler 在 `/debug/vars` 增加顶层 `champion` 字段；不新增 API 端口、protobuf 或选路行为。快照同时保留 `current` 与 `quality_current`，区分已用于决策的版本和底层质量快照版本，候选指标缺失时输出 JSON `null`，并标明客户端发送端 loss 口径。

验证：`go test -mod=readonly ./app/router ./app/metrics -run 'TestRouterChampionStatus|TestChampionStatus|TestChampionQuality|TestChampionStrategy|TestBalancingRuleBuildChampion|TestMetrics' -count=1 -timeout=60s` 通过；`go test -mod=readonly -race ./app/router ./app/metrics -run 'TestRouterChampionStatus|TestChampionStatus|TestChampionQuality|TestMetrics' -count=1 -timeout=90s` 通过；`git diff --check` 与 gofmt 检查通过。原有 `.codegraph/` 未改动。

## 2026-09-08 Champion 配置示例与提交

- 授权：用户明确要求提供配置 sample，并 commit & push 本次改造。
- 范围：本次 Champion 源码、测试、生成文件、设计/使用文档与 JSON 配置片段；不包含原有 `.codegraph/`。
- 完成标准：sample 通过实际配置加载检查；提交仅包含本次任务文件，普通推送至既有 `origin/main`。

- [x] 核验工作区、分支、upstream 与实际 push 地址
- [x] 提供 `docs/examples/champion-quality.json`，补齐业务路由入口与合并说明
- [x] 使用实际 Xray 配置加载器验证 sample

本轮生产 Go 代码未改动，沿用前阶段已完成的聚焦回归、race 和生成一致性结果；新增验证仅针对 JSON sample。实际 push 地址为 `git@github.com:majorcheng/Xray-core.git`，本轮 commit/push 使用用户明确授权。

验证：`go run -mod=readonly ./main run -test -c docs/examples/champion-quality.json` 返回 `Configuration OK.`。该检查仅加载配置，不启动代理或验证示例地址的网络可达性；部署时应合入既有配置并替换 healthcheck URL 和出站标签。

交付方式：检查本次任务文件的暂存差异，创建聚焦提交并普通推送至 `origin/main`；最终提交哈希和远端核验结果通过交付回复及 Git 记录提供。

## 2026-09-08 跟进上游 `37ceb8b4` / `v26.9.8`

- 目标：将官方 `git@github.com:XTLS/Xray-core.git` `main` 的最新 10 个提交合入当前本地 `main`，保留本地 Champion、observatory、reload 和相关自用改造。
- 当前状态：工作区 tracked 文件干净；`main` 与 `origin/main` 同为 `5e669de4`，仅保留未跟踪 `.codegraph/`；当前分支与官方上游已分叉，本地独有 32 个提交、上游独有 10 个提交。
- 上游目标：`37ceb8b4b65ee919fb772a8034e572f76a6e87a2`（`Xray-core v26.9.8`）；共同基线为 `cd4ce973e9f6ef3a7acf9a7030927b4143f9ea47`（`WebSocket client: Avoid panic before real dialing in delayDialConn (#6544)`）。
- 上游变更范围：30 个文件，主要涉及 Go 1.27、REALITY 依赖、Freedom/TUN/Blackhole/XHTTP 修复，以及生成配置文件同步。
- 合流预判：`git merge-tree --write-tree HEAD FETCH_HEAD` 预测 3 个冲突路径：`infra/conf/blackhole.go` 内容冲突、`proxy/blackhole/config.go` 修改/删除冲突、`proxy/blackhole/config.pb.go` 内容冲突；其余路径可自动合并。

### 待执行

- [x] 用户确认后，在隔离 worktree 创建同步分支并合入上游 `FETCH_HEAD`
- [x] 处理 Blackhole 配置冲突，保留本地 health 响应语义并接纳上游配置结构
- [x] 复核自动合并交叉文件与生成文件一致性
- [x] 运行 Blackhole、Freedom、TUN、XHTTP、配置加载及本地 Champion 相关定向验证
- [x] 验证通过后将主工作树快进到同步分支，更新本节 Review 小结并清理临时引用

### 授权边界

- 本轮已完成只读核验、上游 fetch、冲突预判、实际 merge、冲突解决、代码/生成文件修改、测试和主分支快进；默认不 push 到 `origin`，`.codegraph/` 保持原状。

### Review 小结

- 本轮从本地 `5e669de4` 合流官方 `XTLS/Xray-core` `37ceb8b4b65ee919fb772a8034e572f76a6e87a2`（`Xray-core v26.9.8`），在隔离分支生成 merge commit `50f1a9dc657744e4cda7b959d519db60a68c266c`，主工作树随后通过 `git merge --ff-only` 快进到该提交。
- 上游本轮包含 Go 1.27 版本声明、REALITY 依赖更新、Freedom/TUN 兼容性修复、XHTTP `WaitReadCloser` 数据竞争修复、缓冲写入边界修复、Blackhole 自定义响应、Hysteria Unix socket 路径修复及 gRPC 依赖更新。
- Blackhole 三处冲突已解决：采用上游 `Response{type, custom_response_data}` 配置结构；将本地 `health` 迁移为 `response.type = "health"`，运行时继续直接返回 HTTP 204；删除旧 TypedMessage 配置文件与旧生成消息，避免与上游新 wire 结构重复。
- 自动合并交叉文件已复核：本地 Champion/observatory/relay feedback/reload、TLS `allowInsecure` 和 REALITY 缓存仍在；上游 Freedom/TUN、XHTTP、缓冲写入和配置生成变更已接纳。上游同时移除 outbound `proxySettings` 配置入口，改用 `streamSettings.sockopt.dialerProxy`，属于本轮上游既定行为变化。
- 隔离 worktree 定向测试全部通过：Blackhole/配置、Champion/router、observatory/burst、XHTTP、outbound/main/core、Freedom/TUN/common-net、HTTP/SOCKS/reverse/REALITY、TLS，以及相关 race 测试；Hysteria、VLESS outbound、testing scenarios 编译检查通过。
- 主工作树定向复验与 `git diff --check` 通过。一次合并包级测试触发既有资源依赖失败：`infra/conf::TestGeodataConfig` 缺少 `resources/geoip.dat`，`app/router::TestChinaSites` 缺少 `resources/geosite.dat`；本轮未下载资源，已用不依赖这些文件的定向测试完成验证。
- 临时同步 worktree `/tmp/xray-core-upstream-sync-20260908-v2698` 与同步分支已保留至本轮最终核验结束，随后清理；未 push、未修改生产配置或 `.codegraph/`。

## 2026-09-09 跟进上游 `52a412d9` / `v26.9.9`

- 目标：将官方 `git@github.com:XTLS/Xray-core.git` `main` 的最新 5 个提交合入当前本地 `main`，保留本地 Champion、observatory、reload、health 响应和其他自用改造。
- 当前状态：tracked 工作区干净；`main` 与 `origin/main` 同为 `54e6f7d0`，仅保留未跟踪 `.codegraph/`；本地相对官方上游独有 34 个提交，上游独有 5 个提交。
- 上游目标：`52a412d9e2f5c2a5142b1b4e2ab3771dacb8b120`（`Xray-core v26.9.9`）；共同基线为 `37ceb8b4b65ee919fb772a8034e572f76a6e87a2`（`Xray-core v26.9.8`）。
- 上游新增内容：`udpHop` 独立为新的 `finalmask/udphop`（含配置与连接实现），Freedom 在 `sockopt.dialerProxy` 下跳过域名解析和 `finalRules`，修复 VLESS 安全校验，重构 `infra/vformat` 并更新 Go 格式化依赖，版本号升至 `26.9.9`。
- 上游变更范围：41 个文件；双方共同修改 `infra/conf/transport_method.go` 与 `transport/internet/splithttp/dialer.go`。
- 合流预判：`git merge-tree --write-tree HEAD FETCH_HEAD` 仅预测 `transport/internet/splithttp/dialer.go` 内容冲突；该文件包含本地 Champion 质量探测/连接跟踪逻辑与上游移除旧 Hysteria `udphop` 接入的改动，需要手工保留本地质量逻辑并接纳新 finalmask 路径。

### 待执行

- [x] 用户确认后，在隔离 worktree 创建同步分支并合入上游 `FETCH_HEAD`
- [x] 解决 `transport/internet/splithttp/dialer.go` 冲突，保留质量探测/连接生命周期逻辑并移除旧 `quicParams.UdpHop` 接入
- [x] 复核 `infra/conf/transport_method.go` 默认值、QUIC 参数 protobuf 重排、新 `finalmask/udphop` 配置和 Freedom/VLESS 语义
- [x] 运行 finalmask/udphop、XHTTP、Champion/observatory、Freedom/TUN、配置和生成文件相关定向验证及必要 race 测试
- [x] 验证通过后将主工作树快进到同步分支，补充本节 Review 小结并清理临时引用

### 授权边界

- 本轮已完成只读核验、官方 fetch、分叉统计、变更范围审阅、`git merge-tree` 冲突预判、实际 merge、冲突解决、代码/生成文件修改、测试和主分支快进；本轮已获授权 push，未修改或提交 `.codegraph/`。

### Review 小结

- 本轮从本地 `54e6f7d0` 合流官方 `XTLS/Xray-core` `52a412d9e2f5c2a5142b1b4e2ab3771dacb8b120`（`Xray-core v26.9.9`），共同基线为 `37ceb8b4`，在隔离分支生成 merge commit `fd6c293ba52f934a768af36d4879622d95d53684`，主工作树随后通过 `git merge --ff-only` 快进到该提交。
- 上游本轮包含版本号更新到 `26.9.9`、新的 `finalmask/udphop`（配置、protobuf 和连接实现）、Freedom 在 `sockopt.dialerProxy` 下跳过域名解析及 `finalRules`、VLESS 安全校验修复、`infra/vformat` 重构和 Go 格式化依赖更新；同时移除旧 Hysteria `udphop` 实现。
- 唯一代码冲突为 `transport/internet/splithttp/dialer.go`。解决时采用上游移除旧 `quicParams.UdpHop` 的主体，保留本地 `extension` fresh probe、QUIC 质量开始/失败/连接跟踪、下载连接质量继承和 fresh probe 关闭清理逻辑；本地 XHTTP 默认 `maxConcurrency=8..16`、`hMaxReusableSecs=2400..3200` 继续保留。
- 新 `finalmask/udphop` 已通过最小配置构建检查，JSON `mode=intervalLocal`、`interval=5-5`、远端端口/IP 正确生成 `udphop.Config`；旧 `splithttp` `internet.UdpHop` 引用已全部清除。
- 上游新 `infra/vformat` 检查最初命中 8 个本地质量/Champion/HTTP 文件，已使用仓库自带格式化器只格式化这些文件；最终 `go run -mod=readonly ./infra/vformat/main.go -mode check -pwd ./` 通过。
- 隔离 worktree 定向测试通过：`splithttp`、`finalmask/...`、`infra/conf`、Freedom/TUN、VLESS outbound、vformat、core、crypto、pipe、observatory/burst、router、metrics、outbound、HTTP/SOCKS/reverse、REALITY、TLS；相关 race 测试也通过。
- 主工作树最终聚焦复验通过：配置、XHTTP、Champion/observatory、HTTP/SOCKS/reverse/REALITY、TLS、Freedom/TUN、场景编译和 vformat 检查均通过。宽泛测试中的 `app/router::TestChinaSites` 仍依赖缺失的 `resources/geosite.dat`；本轮未下载外部 geodata 资源。另一次 TLS 宽泛测试的 `TestECHDial` 依赖外部 ECH 服务并返回 `tls: server rejected ECH`，不作为本轮代码阻断。
- 临时同步 worktree `/tmp/xray-core-upstream-sync-20260909-v2699` 与同步分支已在最终复验后清理；本轮未修改生产配置，`.codegraph/` 保持未跟踪。

## 2026-09-29 跟进上游 `e5e85ca9`

- 目标与授权：继续维护 fork；按本会话已确认的隔离合流、定向验证、主分支快进与普通 push 流程完成交付。保留本地自用功能与 `.codegraph/`，不部署或改写远端历史。
- 合流前状态：`main` 与刷新后的 `origin/main` 均为 `2b773d8e03436338d81a049a64eff41ffb69daea`，tracked 工作区干净；共同基线 `52a412d9`，双方独有提交为 `36 / 26`。
- 固定上游目标：`e5e85ca9dada936ae736197ad2b7a685972e8e0f`，抓取时官方 main 最新提交（XTLS Vision CloseNotify 修复）；本轮合入 26 个提交、223 个文件，包含 Finalmask 拨号重构、MASQUE、XDRIVE、SS2022 重写、TUN/WireGuard、日志与 geodata 修复。
- 影响与冲突：预测 `proxy/socks/protocol.go`、`transport/internet/memory_settings.go`、`transport/internet/reality/reality.go` 三处冲突；共 15 个双方修改文件。重点保留 SOCKS 行为、REALITY 公钥缓存、XHTTP 质量事件及 XMux 默认值，适配上游 FinalMask 和错误 API。
- 完成标准：上游目标成为 main 祖先；聚焦测试、必要 race 和仓库格式检查通过；提交同步记录、普通 push 并核验远端哈希。
- 验证范围：冲突路径、本地 Champion/observatory/reload/health、受影响的传输与新协议本地测试；跳过生产设备操作、外部存储 live tests、依赖外部 DNS/ECH 与缺失 geodata 的用例。允许获取上游 go.mod 锁定的验证依赖。

- [x] 刷新两端引用、核对基线与工作区、预判冲突
- [x] 在隔离 worktree 合流并解决冲突、复核共同修改文件
- [x] 完成本地补丁及传输定向验证、格式检查，记录扩展检查中的基线缺陷
- [x] 创建合流提交，主分支快进并更新交付记录
- [x] 普通推送 origin/main、核验远端并清理临时 worktree/分支

### 交付记录

- 合流提交：`680c8703d84bde2b8c53407acff24f909a64716e`；两个父提交分别为本地 `2b773d8e` 和官方 `e5e85ca9`。代码实际差异为 224 个文件（223 个上游文件加本地 H3 回归测试调整）。提交前 `git diff --cached --check` 通过，`go.mod` / `go.sum` 与官方目标一致。
- `main` 已通过 `git merge --ff-only` 快进；`git push origin main` 成功将 fork 从 `2b773d8e` 更新到 `680c8703`，随后 `git ls-remote origin refs/heads/main` 核验一致，领先/落后为 `0 / 0`。本记录另作 docs 提交交付，最终分支哈希以该提交后的远端核验为准。
- 提交前再次查询官方 main，仍为 `e5e85ca9dada936ae736197ad2b7a685972e8e0f`；该目标已成为本地 main 的祖先。临时 worktree `/tmp/xray-core-upstream-sync-20260929-e5e85ca9` 和分支 `sync/upstream-20260929-e5e85ca9` 已清理，`.codegraph/` 保持未跟踪。

### 合流与兼容处理

- 三处文本冲突已解决：SOCKS 保留本地 `io.ReadFull` 握手与账号/响应校验；MemoryStreamConfig 同时引入上游 `cnc` 和本地 `OutboundQuality`；REALITY 保留 ML-DSA 公钥缓存和 `randRange`，接纳上游 CloseNotify 抑制。
- 适配上游删除错误级别链式 API 的变更，清除本地 Champion 配置和 SOCKS 校验残留的 `.AtError()` / `.AtWarning()`；未恢复旧 API。
- XHTTP 接入上游 FinalMask 拨号，保留 fresh probe 绕过连接池、QUIC 质量事件、下载连接 reporter 继承及探测连接关闭；现有 H3 生命周期测试改为经过 `ToMemoryStreamConfig -> FinalMask`，验证真实 loopback 握手、HTTP 204、时延和关闭事件。
- 自用 XMux 默认值保留：`maxConcurrency=8..16`、`maxConnections=0..0`、`hMaxRequestTimes=600..900`、`hMaxReusableSecs=2400..3200`；Champion/observatory/runtime 与 relay feedback、routing/log reload、Blackhole health HTTP 204、TLS `allowInsecure` 均保留。
- 上游兼容变化：WireGuard 移除 `domainStrategy` 和 `remoteDNS` 的 `local` 特殊模式；FakeDNS 默认 IPv6 池改为 `2001:2::/48`；udpHop protobuf 移除 socket 配置字段并调整 IP/端口字段编号，旧二进制配置应重新生成。此次未检查或修改生产配置。

### 验证记录

环境：Go 1.27.1、Linux amd64；使用 `-mod=readonly` 和 `-count=1`，仅获取上游锁定的依赖。

- 普通测试通过：`go test -mod=readonly -count=1 -timeout=180s ./proxy/socks ./proxy/http ./proxy/blackhole ./transport/internet/reality ./transport/internet/splithttp ./common/errors ./common/log ./app/log`。
- 传输/协议测试通过：`go test -mod=readonly -count=1 -timeout=180s ./transport/internet/finalmask/... ./transport/internet/hysteria ./proxy/masque ./transport/internet/masque/... ./proxy/shadowsocks_2022 ./proxy/tun ./proxy/wireguard ./common/geodata/strmatcher`。输出 `[no test files]` 的包（包括 WireGuard、udpHop）仅完成编译检查。
- XDRIVE 本地测试通过：`go test -mod=readonly -count=1 -timeout=180s -skip '^TestLive' ./transport/internet/xdrive`；明确排除外部存储测试。TUN 的 DNS 测试使用命令替身和未启动的本地实例，未修改系统 DNS 或创建 TUN 设备。
- DNS 本地测试通过：`go test -mod=readonly -count=1 -timeout=60s ./app/dns -run '^TestMayUseSystemResolver$'`、`go test -mod=readonly -count=1 -timeout=60s ./app/dns/fakedns`。
- 配置测试通过：`go test -mod=readonly -count=1 -timeout=180s ./infra/conf -run 'Test(Blackhole|TLSConfig|SplitHTTP|HeaderCustom|XDrive|Masque|XMC|VLess|HTTPServer|Socket|Socks|Routing|Router|Config_Override|XrayConfig|Tun|WireGuard)'`。
- 主程序/core/VLESS 编码测试通过：`go test -mod=readonly -count=1 -timeout=180s ./main ./core ./proxy/freedom ./proxy/vless/... ./infra/vformat/...`；无测试文件的包仅编译。TLS 本地证书测试通过：`go test -mod=readonly -count=1 -timeout=180s ./transport/internet/tls -run 'Test(CertificateIssuing|ExpiredCertificate|InsecureCertificates)$'`。
- 本地质量功能 race 测试通过：`go test -mod=readonly -race -count=1 -timeout=60s ./transport/internet/splithttp -run '^TestQUICQuality'`；同参数运行 `./app/proxyman/outbound -run '^Test(Interfaces|Outbound|RelayAware)'` 通过。`./app/observatory/... ./app/metrics ./app/reverse` 在首次组合 race 检查中各自通过。
- Champion/router/reload race 测试通过：`go test -mod=readonly -race -count=1 -timeout=180s ./app/router -run 'Test(Champion|BalancingRuleBuildChampion|RouterChampion|ReloadRules|RoundRobinStrategy|RandomStrategy|LeastPingStrategy|LeastLoadStrategy|SimpleRouter|RoutingRule)'`。
- 场景包编译检查通过：`go test -mod=readonly -run '^$' ./testing/scenarios`（未执行端到端场景）；仓库格式检查通过：`go run -mod=readonly ./infra/vformat/main.go -mode check -pwd ./`。

### 已确认的验证限制

- 扩展 race 检查发现 `Test_ListenXHAndDial_QUIC` 的 TLS 证书刷新 slice 竞争（`tls/config.go:90/253`）及测试自身 `serverClosed` 竞争，`TestTagsCache` 的标签缓存指针与测试停止标记竞争；扩展 router 检查中 `TestSimpleBalancer` 因缺少 Xray context panic。
- 在合流前主工作树 `2b773d8e` 分别运行 `go test -mod=readonly -race -count=1 -timeout=60s ./transport/internet/splithttp -run '^Test_ListenXHAndDial_QUIC$'`、同参数 `./app/proxyman/outbound -run '^TestTagsCache$'`，以及 `go test -mod=readonly -count=1 -timeout=60s ./app/router -run '^TestSimpleBalancer$'`，三者均复现相同失败。相关实现/测试本轮未改动（TLS config 仅移除错误级别调用），作为原有缺陷保留记录，不宣称包级 race 全绿。
- 诊断与本地证据：`/tmp/xray-sync-20260929-debug/DEBUG.md`、`/tmp/xray-sync-20260929-baseline-{outbound,router,splithttp}.log`；本轮质量/routing/relay 的聚焦 race 日志为 `/tmp/xray-sync-20260929-{quality-race,router-focused,outbound-focused}.log`。
- 未运行需要 geodata 资源、外部 ECH/DNS、真实存储或生产设备的测试；未进行 Windows/macOS/FreeBSD 运行验证或生产部署。

## 2026-10-12 跟进上游 `2bea2df6` / `v26.10.10`

### 合流前证据与范围

- 目标：将官方 `git@github.com:XTLS/Xray-core.git` `main` 的最新提交合入自有 fork，保留本地 Champion、observatory、reload、质量反馈和 TLS 自用语义。
- 合流前本地 `main` 为 `c8ab38b9ba270fa48e39627a3cc73ce5b297e7ce`，`origin/main` 为 `b5ac640c40fb1435e523c9f92a7e70531c098d7c`；本地相对 `origin/main` 已领先 21 个提交。工作区原有未提交 `infra/conf/vless.go`、`infra/conf/xray.go`、`infra/conf/xray_test.go`、`tasks/todo.md` 和未跟踪 `.codegraph/`，均未纳入本轮合流。
- 官方目标为 `2bea2df6a1f401a381550466677e53126a1429e3`；共同基线为 `7da5dae6502b787fc6d903863e9a6c5043d107a2`，双方独有提交为 `39 / 18`。上游本轮改动 94 个文件，包含 18 个提交。
- `git merge-tree --write-tree HEAD FETCH_HEAD` 预判 4 个冲突：`app/router/config.pb.go`、`app/router/router.go`、`infra/conf/router_test.go`、`transport/internet/tls/config.pb.go`。实际在 `/tmp/xray-core-upstream-sync-20261012-2bea2df6` 隔离 worktree、`sync/upstream-20261012-2bea2df6` 分支中合流。

### 待执行

- [x] 核对官方目标、分叉、远端 push 地址、工作区改动和 `.codegraph/` 保留边界
- [x] 在隔离 worktree 合入上游并解决 Router/TLS 生成文件及测试冲突
- [x] 复核上游 Lua、轻量 TUN、MASQUE WARP、TLS RootCA 和 Hysteria 变更对本地补丁的影响
- [x] 完成聚焦普通/race/编译/格式/protobuf 往返验证
- [x] 主工作树快进、普通推送并核验 `origin/main`

### 合流与兼容处理

- Router 采用上游原子规则/平衡器快照和 Lua 路由脚本；恢复本地 `StrategyChampionConfig`、`GetChampionStatus`，将 `balancing.go` 的查找迁移到原子快照，并保留 replace reload 更新 `domainStrategy` 的语义。
- `app/router/config.proto` 同时保留本地 Champion 配置并接纳上游 `Config.script=4`；`transport/internet/tls/config.proto` 保留自用 `allow_insecure=1` 并接纳 `use_system_ca=23`。本机没有 `protoc`，生成文件基于现有 protobuf 描述符做最小字段合并，已通过真实 marshal/unmarshal 往返检查。
- TLS 接纳上游内置 RootCAs 默认路径与 `useSystemCA` 配置，保留 `allowInsecure` 的显式跳过证书校验行为；MASQUE 新增 WARP 配置，DNS/路由新增 Lua 脚本，TUN 从 gVisor 栈迁移到轻量 TCP/IP 栈。
- 上游依赖同步为 `github.com/yuin/gopher-lua`、`layeh.com/gopher-luar`、`golang.org/x/crypto/x509roots/fallback`，并将 `golang.org/x/net` 升至 `v0.60.0`。

### 验证记录

环境：Go 1.27.2、Linux amd64；使用 `-mod=readonly`、`-count=1`，只获取上游 go.mod 锁定依赖。

- `go test -mod=readonly ./app/router -run 'Test(Champion|RouterChampion|ReloadRules|Lua|Script)' -count=1 -timeout=180s` 通过；同参数 `-race` 通过。
- `go test -mod=readonly ./infra/conf -run 'Test(Router|TLSConfigAllowInsecure|Masque|Tun)' -count=1 -timeout=180s` 通过；主工作树额外的 `TestOutboundWithoutTransportSecurity` 也通过。
- `go test -mod=readonly ./app/dns -run 'Test(ReadLua|CallLua|LuaDNS|DNSScriptQuery|DNSScriptRejects|DNSScriptFakeDNS)' -count=1 -timeout=180s`、`./common/lua` 全测通过；`./transport/internet/tls` 的证书/固定证书用例通过。
- `go test -mod=readonly ./transport/internet/masque/... ./proxy/masque -skip 'Cloudflare'`、`./proxy/tun -run 'Test(TCP|Checksum|Handler)'`、`./transport/internet/hysteria ./app/dispatcher` 均通过。
- 变更包 `go test -mod=readonly -run '^$'` 编译通过，覆盖 app/dispatcher、app/dns、app/router、common Lua/geodata/log/mux/platform、core、infra/conf、proxy socks/TUN、FinalMask XDNS、Hysteria、MASQUE 和 TLS；`go run -mod=readonly ./infra/vformat/main.go -mode check -pwd ./` 通过。
- Router/TLS 新旧字段真实 protobuf 往返通过；`git diff --cached --check`、主工作树 `git diff --check` 通过。
- 合流提交为 `42d3408b514a681163428c1fb7efcaabf1ceeea1`，父提交为本地 `c8ab38b9` 和官方 `2bea2df6`。主工作树已 `git merge --ff-only` 快进；`git push origin main` 成功，`git ls-remote origin refs/heads/main` 与本地一致，领先/落后为 `0/0`。

### 已确认的验证限制

- `app/dns::TestDNSScriptGeoIPFallback` 依赖缺失的 `resources/geoip.dat`；未下载外部 geodata，非 GeoIP Lua 用例已通过。
- TLS 全包测试中的 `TestECHDial` 依赖外部 `1.1.1.1:53` 和 ECH 服务，本环境出现 DNS 超时/ malformed ECH；本地证书、固定证书与配置用例已通过。
- 未运行全仓 `go test ./...`、Windows/macOS/FreeBSD 运行验证、真实 MASQUE/WARP 外部服务和生产设备/运行态部署；原有未提交自用限制改动和 `.codegraph/` 保持在工作区。

## 2026-10-13 跟进上游 `c77a4d0e`

### 合流前证据与范围

- 目标：把上游官方 `main` 的后续 Lua、base64、MASQUE XMUX 改动合入自有 fork，并完成此前保留在工作区的 VLESS/Trojan 明文出站限制移除及任务记录提交。
- 合流前代码提交为 `2ac321b5`，任务记录提交为 `e588ef03`；本地相对 `origin/main` 领先 2 个提交，`.codegraph/` 继续保持未跟踪。
- 官方目标为 `c77a4d0e4932a53f3eeafafdfef877b56fd660ad`，共同基线为 `2bea2df6a1f401a381550466677e53126a1429e3`，双方独有提交为 `41 / 2`；上游本轮变更 43 个文件。
- `git merge-tree --write-tree HEAD FETCH_HEAD` 预判 `infra/conf/router_test.go` 冲突；实际合流还因本地明文限制删除与上游 MASQUE 条件修改同文件，在 `infra/conf/xray.go` 出现语义冲突。合流在 `/tmp/xray-core-upstream-sync-20261013-c77a4d0e` 隔离 worktree 完成。

### 待执行

- [x] 刷新官方上游和 origin，核对共同基线、分叉与真实冲突路径
- [x] 先提交此前保留的 VLESS/Trojan 配置改动和任务记录，保持 tracked 工作区完整
- [x] 合入上游 inline Lua/base64/MASQUE XMUX 改动，解决 Router 测试和 outbound 条件冲突
- [x] 完成配置、Router、DNS Lua、base64、MASQUE、编译、race 和格式验证
- [x] 快进主工作树、补充本节记录并准备推送远端

### 合流与兼容处理

- `infra/conf/router.go` 采用上游 inline Lua 脚本语义，脚本与 `domainStrategy`/rules 同时配置时返回冲突错误；保留本地 Champion strategy 分支。
- `infra/conf/router_test.go` 保留本地 Champion 配置测试，替换旧的文件路径脚本测试为 inline 脚本互斥和空脚本测试。
- `infra/conf/xray.go` 保留本地删除 `validateOutboundTransportSecurity` 的结果，允许 VLESS/Trojan 公网明文配置；接纳上游 MASQUE XMUX 支持，删除旧的 MASQUE mux 禁止检查并保留 transport/outbound 类型校验。
- 上游新增 `common/base64` 编解码命令与 `xray base64 encode/decode [-gzip]`，Lua 支持 inline script，MASQUE 客户端默认 `maxConnections=1` 并扩展 XMUX 连接处理；本地 Champion、TLS、observatory/reload 和 `.codegraph/` 边界保持不变。

### 验证记录

环境：Go 1.27.2、Linux amd64；使用 `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local` 和 `-mod=readonly`。

- `go test -mod=readonly ./infra/conf -run 'Test(Router|OutboundWithoutTransportSecurity|XrayConfig|VLessOutbound|VLessInbound|Masque|TLSConfigAllowInsecure|SocketConfig|SplitHTTPConfigDefaultXmux)' -count=1 -timeout=180s` 通过。
- `go test -mod=readonly ./app/router -run 'Test(Champion|RouterChampion|ReloadRules|Lua|Script)' -count=1 -timeout=180s` 通过；同范围 `-race` 通过。
- `go test -mod=readonly ./app/dns -run 'Test(ReadLua|CallLua|LuaDNS|DNSScriptQuery|DNSScriptRejects|DNSScriptFakeDNS)' -count=1 -timeout=180s`、`./common/lua`、`./common/base64` 通过。
- `go test -mod=readonly ./transport/internet/masque/... ./proxy/masque -skip 'Cloudflare'` 通过；变更包编译检查覆盖 app/dns、app/router、base64、Lua、infra/conf、MASQUE、SplitHTTP 通过。
- `go run -mod=readonly ./infra/vformat/main.go -mode check -pwd ./`、`git diff --cached --check` 通过；合流提交为 `2a3e29b5`，父提交为本地 `e588ef03` 和官方 `c77a4d0e`。

### 已确认的验证限制

- `app/dns::TestDNSScriptGeoIPFallback` 仍依赖缺失的 `resources/geoip.dat`；非 GeoIP Lua 用例已通过，未下载外部 geodata。
- 未运行全仓 `go test ./...`、外部 ECH/WARP 服务、真实 TUN/生产设备和跨平台运行验证。

## 2026-11-14 Champion 评审与修正

- 授权：用户先要求从合理性、稳定性和日志可读性评审 champion，再要求按评审结果实现，最后要求复审并按复审结果修正代码，随后要求推送到 `origin/main`。未部署。
- 影响：`app/router/strategy_champion*.go`、`app/router/config.go`、`docs/champion.md`、ADR 0001 与本计划；`/debug/vars` 的 champion 状态只新增字段。

- [x] 评审并修正旧模式计票键、挑战者轮换、非首选擂主劣化、决策与提交竞态、质量模式墙钟回拨、回退与切换日志
- [x] 复审并修正锁外读取观测、最后一轮候选晋级、质量轮换复用证据、日志 tag 边界和状态分数口径
- [x] 补充回归测试，同步使用文档与 ADR

结果：

- 旧模式在策略锁内读取观测、决策并提交，提交顺序与读取顺序一致。内置 observatory 只复制内存状态；锁顺序为 `s.mu`、`statusLock`、`hp.access`，后两者的临界区内没有路由调用。
- 计票键只含参与比较的分数，runtime feedback 刷新时间戳不计票。挑战者轮换保留总票数；晋级目标自身至少有门槛一半的票（向上取整），preferred 经普通挑战回切也按此计算。
- 质量模式按挑战者分别记录票数与已计票证据；日志与状态新增 `challenger_wins`、`challenger_required_wins`。旧快照按 Version 丢弃，墙钟回拨不再冻结故障切换。
- 日志带 `balancer`，分数缺失时输出 `none`/`unknown`/`dead`；tag 是 `none` 或含空白、`=`、引号、不可打印字符时加引号。轮询回退只在进入和退出时记录。`off` 模式状态的 `score_ms` 改用与选路相同的综合分数。

验证记录（Go 1.27.3、Linux amd64）：

- 修正前用临时测试复现 6 个场景：两轮测量计 4 票、旧快照撤销晋级、最后一轮候选晋级、preferred 绕过回切计数、质量轮换复用证据、质量最后一轮候选晋级。临时文件已删除。
- `go test -race -count=10 -run 'Champion|BalancingRuleBuildChampion' ./app/router/` 通过；`./app/metrics/`、`./app/observatory/...` 通过。
- `go test -count=1 ./app/router/` 只有 5 个既有失败，HEAD 上同样失败：`TestChinaSites`（缺 `resources/geosite.dat`）、`TestLocalOSRule`（`this rule has no effective fields`）、`TestRouterScriptBalancerReload`、`TestRouterScriptConcurrentBalancerReload`、`TestSimpleBalancer`（`X is not in context.`）。
- `go vet ./app/router/ ./app/metrics/`、`gofmt`、`go run -mod=readonly ./infra/vformat/main.go -mode check -pwd ./`、`git diff --check` 通过。

遗留：

- 质量模式 `quality_evidence_missing` 会清零挑战，ADR 写的是“短暂无新样本暂停”；超过 10s 未评估即重新累计保持文档既定行为。本轮均未改。
- `pickQuality`、`championStatus`、`makeChampionQualityCandidate` 既有长度超过 80 行；本轮只在前两者各增加 2 行。
- 未做实网、长时间运行或生产验证。

## 2026-11-14 Champion 质量模式计票与冷启动

- 授权：用户在讨论方案后要求改动 1、2、3 一起做，复核修正后要求推送到 `origin/main`。未授权远端采集数据或部署。
- 背景：172.16.0.1 上 out_us 8 天内性能换线 49 次。按代码推断：探测间隔 29s 时窗口只有 2–3 个样本，单个慢样本让 P 偏高约 68s；现任运行时 RTT 只要略高于基线就刷新证据，每 5s 计一票，约 20s 凑满 4 票。
- 影响：`app/router/strategy_champion_quality.go`、新测试文件、`docs/champion.md`、ADR 0001 与本计划。不改配置、proto、wire format 和状态字段结构。

- [x] 改动 1：运行时票只在运行时分量 D+max(F,L) 本身（滚动分和最近分）落后晋级门槛，或挑战者 rank 更好时计入
- [x] 改动 2：探测票要求现任有新探测样本、挑战者有新证据，且用现任最新样本代替 P 后仍落后门槛；“现任新证据”改用探测样本时间
- [x] 改动 3：冷启动（新实例或 tentative）时，首选在观测范围内但没有任何探测结果且未确认故障，继续按未验证使用首选；故障切换和代次变化不等待
- [x] 质量决策日志增加 `vote=`；`current_evidence_at` 改为最近一次计票时现任探测样本时间
- [x] 回归测试先在旧代码上失败；同步文档与 ADR；格式化与验证

结果：

- `recordWin` 改为按票型计票并返回票型：探测票要求现任有新探测样本、挑战者有新证据，且 `qualityLatestLeads` 成立；运行时票要求现任有新运行时证据，且 `qualityRuntimeLed` 成立；`preferred_near` 只计探测票。首票也必须有支持证据；挑战者自身票数同样封顶到门槛。
- `qualityCandidates` 返回首选是否待首个探测结果；`reselect` 在冷启动或 tentative 且首选待结果时继续按 `quality_unverified` 处理。故障切换和代次变化不等待。
- `pickQuality` 由 132 行拆到 78 行（`reselect`、`qualityChallenger`、`qualityCandidates`）；质量日志函数原样移到 `app/router/strategy_champion_quality_log.go`，主文件 407 行。
- 新增 `app/router/strategy_champion_quality_vote_test.go`：单个慢样本不晋级、持续慢探测按探测节奏晋级（约 90s）、运行时劣化约 20s 晋级、冷启动等待首选、首选失败/不在观测范围/已 down 时不等待、故障切换不等待。前四项在旧代码上失败，后两项为保护性测试。

验证记录：

- `gofmt -l app/router/` 无输出；`go vet ./app/router/` 通过；`go run ./infra/vformat/main.go -mode check -pwd ./` 通过；`git diff --check` 通过。
- `go test -race -count=10 -run 'Champion|BalancingRuleBuildChampion' ./app/router/` 通过。
- `go test -count=1 ./app/metrics/ ./app/observatory/...` 通过；`./app/router/` 全量仅既有 5 项失败（`TestChinaSites` 缺 `geosite.dat`；`TestLocalOSRule`；`TestRouterScriptBalancerReload`、`TestRouterScriptConcurrentBalancerReload`、`TestSimpleBalancer` 为 `X is not in context.`），跳过这 5 项后通过。

遗留：

- 现任探测本身偏慢的原因（复用繁忙 xmux 连接或新建连接握手）未验证；单次探测失败仍会让现任成为 Suspect；有流量刷新运行时证据时降为可靠性等级 1，下一次成功探测前约 20s 即可切换。
- 冷启动等待首选首个结果没有计时器；首个探测样本含握手时仍可能偏高。
- 探测间隔较长时，只有探测证据的劣化切换明显变慢（29s 时约 1.5min）；现任抖动时切换约慢一半。
- 未做实网、长时间运行或生产验证；配置建议仍是把 `probeInterval` 调到 10s，`candidateObservationCount` 保持 4。

## 2026-11-14 Champion 证据记账复核修正

- 授权：用户要求“检查一下review结果，并修正”，随后要求推送到 `origin/main`。未部署。
- 复核结论：review 的三项均成立，均在修正前用回归测试复现。
  1. 重新计数时 `resetDuel` 同时清空现任证据游标：`preferred_near` 用过的现任探测样本在转为 `quality_promoted` 后被原样重读，又计一票（修正前 `wins=1`，应为 0）。
  2. 任一票都同时推进探测与运行时游标：运行时票消耗未用的探测样本，下一轮探测票被吞（修正前 `wins=2`，应为 3）；探测票消耗未用的运行时证据（修正前 `wins=1`，应为 2）。状态接口的证据时间与实际所用观测不符。
  3. 冷启动等待首选期间，每个新快照版本都经 `selectTag` 刷新 `lastSwitch`：`last_switch_at` 持续变化，日志 `cooldown_remaining` 一直是 30s。
- 影响：`app/router/strategy_champion_quality.go`、`app/router/strategy_champion_quality_log.go`、`app/router/strategy_champion_quality_vote_test.go`、`docs/champion.md`、ADR 0001。状态 JSON 字段结构不变；质量日志新增三个字段。

- [x] 回归测试先在修正前失败
- [x] `resetDuel` 只清计票；现任证据游标属于擂主任期，由 `selectTag` 清空
- [x] `recordWin` 按票型推进游标：探测票推进现任探测样本与挑战者证据，运行时票只推进运行时证据
- [x] `selectTag` 只在 tag、代次或验证状态变化时更新 `lastSwitch`
- [x] 日志增加 `current_evidence_at`、`candidate_evidence_at`、`runtime_evidence_at`；同步文档与 ADR；格式化与验证

结果：

- 新增测试 `TestChampionQualityVoteConsumesOnlyUsedEvidence`（两个子测试）、`TestChampionQualityRecountDoesNotReuseEvidence`、`TestChampionQualityPendingPreferredKeepsSwitchTime`，修正前全部失败。
- 日志的 `evidence_at` 仍是选中线路的综合证据时间；本票所用观测看三个新字段，字段放在 `vote=` 之前，`vote=... wins=...` 保持相邻。

验证记录：

- `gofmt -l app/router/` 无输出；`go run ./infra/vformat/main.go -mode check -pwd ./` 通过；`go vet ./app/router/` 通过；`git diff --check` 通过。
- `go test -race -count=10 -run 'Champion|BalancingRuleBuildChampion' ./app/router/` 通过。
- `./app/router/` 跳过既有 5 项失败后通过；`go test -count=1 ./app/metrics/ ./app/observatory/...` 通过。

遗留：

- 重新计数后，若现任只有探测证据，首票要等下一次探测（29s 间隔时最多约 29s）。
- 自定义 observatory 若给出不含单调时钟的证据时间且墙钟回拨，游标会让性能票在整个任期内停到新样本时间追上为止；明确故障的接管不受影响。内置 `QualityStore` 用 `time.Now`，带单调时钟，不受影响。

## 2026-11-15 Champion 冷启动驻留显式首选

- 授权：用户要求按方案 A 实现，并按 W1 处理“首选首个探测偶发失败”（“按照A实现，以及路径2做W1”）。上游 `74cbdf46` 合流后提交并推送到 `origin/main`，未部署。
- 背景：部署中的首选 RackNerd 首轮探测 415.83ms，另一条 BestVM 373.88ms（首轮普遍约为稳态的 2.1 倍），冷启动据此直接选了 BestVM；稳态后差距只有 10–14%，低于 15% 晋级门槛，首选直到重启都无法回切。原因是冷启动用接近窗口 `max(10ms, 5%)`、稳态用晋级门槛 `max(20ms, 15%)`，首轮抖动直接决定了擂主。
- 方案 A：显式 preferred 是没有经过验证的擂主时的默认擂主，即首次选择或现任仍是未验证状态时；其他候选仍要按普通晋级门槛、票数和冷却替换它。故障切换、候选消失、代次变化以及未配置 preferred 时行为不变。
- 方案 W1：首选还没有可用探测结果（从未探测、首次探测失败、样本过期）时继续等待，不再把首个失败当作“已有结果”；累计两次独立失败确认 unavailable 后才按最佳候选起步。
- 影响：`app/router/strategy_champion_quality.go`、两个测试文件、`docs/champion.md`、ADR 0001 与本计划。不改配置、proto、wire format 与状态字段结构；新增日志理由 `quality_initial_preferred`。

- [x] `reselect` 增加 `coldStart` 参数：首选可用且与最佳候选可靠性同级时驻留首选，理由 `quality_initial_preferred`
- [x] `qualityCandidates` 的 pending 改为“首选还没有可用探测结果且未确认故障”
- [x] `pickQuality` 抽出 `qualityPreferred`，区分显式首选与候选顺序兜底，并把 `coldStart` 限定在没有经过验证的擂主时
- [x] 改写按旧规则写的 5 个测试；新增生产回放、首选降级、故障切换后回切门槛 3 个测试
- [x] 同步文档与 ADR；格式化与验证

结果：

- 生产回放：首选 415.83ms、另一条 373.88ms 冷启动驻留首选（旧规则选 373.88ms）；随后 8 轮 200ms 对 175ms 不切换。
- 首次探测失败时继续按 `quality_unverified` 使用首选，拿到可用结果后转为 `quality_initial_preferred`；首选 unavailable、不在观测范围或可靠性更差时按最佳候选起步，理由 `quality_initial_best`。
- 故障切换后首选恢复不回切：恢复只重新获得资格，仍要按普通晋级凑票。
- `pickQuality` 由 82 行降到 78 行；`makeChampionQualityCandidate` 84 行，与本次改动无关。

验证记录：

- `gofmt -l app/router/` 无输出；`go vet ./app/router/` 通过；`go run ./infra/vformat/main.go -mode check -pwd ./` 通过；`git diff --check` 通过。
- `go test -race -count=1 -run 'Champion|BalancingRuleBuildChampion' ./app/router/` 通过。
- `./app/dispatcher/...`、`./app/observatory/...` 通过。`./app/router/` 仍有既有失败：`TestChinaSites`（缺 `resources/geosite.dat`）、`TestLocalOSRule`、`TestRouterScriptBalancerReload`、`TestSimpleBalancer`（`X is not in context.`）；在 `git archive HEAD` 的干净副本上同样失败，与本次改动无关。
- 上游 `74cbdf46` 合流后在新基线复验：`go build ./...`、`go vet ./app/router` 通过；`go test ./app/router -run 'Test(Champion|BalancingRuleBuildChampion|RouterChampion|ReloadRules|ObservatoryOverlay)'` 普通与 `-race` 通过。

遗留：

- 明显更差的首选会继续承担新流，直到普通晋级完成：`candidateObservationCount` 8、探测间隔 11s 时约 1.5 分钟，29s 时约 4 分钟（每票需一个新探测样本）。
- 首选首个探测失败时最多多等一个探测周期，期间新流仍在首选中。
- 故障切换后首选恢复仍要满足接近窗口或普通晋级才回切，不会因恢复而回到首选。
- 需要重新编译部署并重启 xray 才生效；未做实网或长时间运行验证。

## 2026-12-12 上游 ea4ba94d 合流（features 移除、VLESS Multiplex 改名、XDRIVE 重构）

- 授权：用户要求“分析上游的更新，维护我们自己的repo，先给方案”，review 方案后指示“review 方案，并执行”。
- 上游范围：merge-base `61fc41d2` → tip `ea4ba94d`，含 `78275015`（删除 features 目录、pipe/link 移入 common）、`7a229698`（VLESS Multiplex `(xudp)Concurrency` 改名 `(xudp)MaxInnerConns`，新增 `(xudp)MaxReuseTimes`，默认 1024，XDRIVE 无限）、`c932fd8f`（XDRIVE 选择性确认等优化，breaking）、`ea4ba94d`（QUIC HTTP/3 暂时关闭 ChromeParrot）。
- 方案：一次性合并上游 tip，不按提交分段。理由：`proxy/vless/multiplex/client.go` 同时被架构迁移和字段改名改动，分段合并要解两次同一冲突。冲突 13 处，与合流预演一致。
- 影响：329 个文件，+6805/−13825；删除 `features/`，新增 `app/observatory/extension/`（signal 与 quality 契约）与 `core/reload.go`；删除 XDRIVE 单测 4 个文件约 1400 行（上游行为）。

- [x] `features/*` 迁移：`features/routing/session`→`app/router/session`、`features/routing`→`app/routing`、`features/stats`→`app/stats`、`features/outbound`→`app/outbound`、`features/policy`→`app/policy`、`features/dns`→`app/dns/types`（包名仍是 `dns`）、`features/extension`→`app/observatory/extension`、`transport/pipe`→`common/pipe`、`transport.Link`→`buf.Link`（30 个文件）
- [x] 自注册改显式注入：observatory/burst `New` 去 error，`router.Init` 增加 observer，`dispatcher.Init` 增加 observer，`commander.Dependencies` 承接 router/stats/observer
- [x] 本地扩展点改显式依赖：Champion `InjectContext`→`attachObservatory(obs observatory.Observatory)`（传 nil 时退化为轮询，与旧 `OptionalFeatures` 一致）；observatory/burst 用 `ohm.Select` 取代 `HandlerSelector` 断言；outbound handler 从 `proxy.Dependencies.Observatory` 取质量接口；metrics 直接持有 `*router.Router`
- [x] 解导入环 `core → app/router/command → core`：reload 所需的配置解析改为 `commander.Dependencies.LoadRoutingConfig` 钩子，`core.LoadConfig` 的调用与 router 段提取挪到 `core/reload.go`
- [x] 保留本地行为：champion 冷启动与质量选择、observatory 运行时反馈覆盖、relay 失败边界、fresh quality probe 旁路、reload 命令、访问日志耗时、`allowInsecure`、SplitHTTP XMux、VLESS reverse
- [x] VLESS 旧字段：保持上游“旧 `mux` 整体忽略”的语义，并在检测到 `concurrency`/`xudpConcurrency` 时追加改名提示日志；不静默接受旧字段
- [x] 迁移测试到新 API：`BalancingRule.Build(ctx, ohm, observer)`、`NewRoutingServer(router, stats, loadConfig)`、`vless.Multiplex{MaxInnerConns, XudpMaxInnerConns}`、观测器测试去掉 `Type()`；`reload_test.go` 随 `extractRoutingConfig` 移入 `core/`

结果：

- `go build ./...` 通过；全部测试包编译通过。
- `go vet ./...` 与基线逐条比对：无新增告警；基线 3 条 XDRIVE lock-copy 告警随上游删除文件消失。
- `go run ./infra/vformat -mode check`、`go run ./infra/vprotogen -mode check` 通过。
- `go test ./...`：仅剩基线既有失败——`app/dns` `TestDNSScriptGeoIPFallback`（缺 `resources/geoip.dat`）、`app/router` `TestChinaSites`（缺 `resources/geosite.dat`）、`common/geodata` 4 项（同上）、`transport/internet/tls`（本地证书依赖）；在 `9201fc69` 主工作树逐项复现。
- `go test -race` 通过：`./app/dispatcher/`、`./app/observatory/...`、`./app/router/command/`、`./proxy/vless/multiplex/`、`./app/proxyman/outbound/`、`./app/router -run 'TestChampion|TestObservatory|TestBalanc|TestRouterScript|TestRouting'`。

遗留：

- XDRIVE 无真实 Google Drive、S3 后端可用，未做端到端与跨版本兼容验证；发布前需补。
- 上游删除了 XDRIVE 绝大多数单测，回归覆盖变薄；建议后续补 fork 侧最小回归（选择性确认乱序、watchdog、session/body 释放）。
- 旧 `mux.concurrency` 只是告警不报错，已部署配置会静默变成“Multiplex 未启用”，升级时需要人工核对配置。
- VLESS Multiplex 与 XDRIVE 的默认值变化（`MaxReuseTimes` 默认 1024、XDRIVE 65535）会改变连接复用行为，需要实网观察。
