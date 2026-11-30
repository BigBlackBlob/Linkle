# Bilibili「看视频」验收报告

**验收日期**：2026-11-30  
**基准实现**：`47eedf97` 之后的当前工作树  
**服务地址**：前端 `http://127.0.0.1:5174`，后端新实例 `http://127.0.0.1:18082`  
**测试视频**：`BV1GJ411x7h7`（官方 MV）  
**浏览器**：Chromium，Playwright，移动端上下文 `430×932`，touch enabled

## 结论

后端视频代理和 Bilibili 音画分离播放链路可用。真实浏览器复测确认视频轨和音频轨同时播放，视频轨失败不会拖垮音频轨。

首轮验收的唯一**产品缺陷**是移动端视频面板覆盖了房间级暂停按钮，导致用户无法通过可见控制暂停播放。该缺陷已修复：面板在手机布局下改为停靠右上角，不再与底部控件区重叠。修复后第 14、24、25 项均通过。

仍待补齐的是**覆盖缺口**而非产品缺陷：双客户端同步、浏览器拖动 seek、音频流主动失败回退、以及非 Bilibili 曲目切换后的面板清理，均未形成完整证据。

> **本报告已由修复轮次更新。** 首轮验收在第 14、24 项失败（移动端视频面板拦截暂停按钮）。
> 该缺陷已定位根因并修复，修复后重测结果见「修复轮次复测」一节与验收清单的对应条目。

## 验收清单

| # | 结果 | 验收内容与证据 |
|---:|:---:|---|
| 1 | ✅ | `Range: bytes=0-1023` 视频请求返回 `206`，`Content-Range: bytes 0-1023/20872903`，长度 `1024`。新后端为 `18082`。 |
| 2 | ✅ | 完整视频请求返回 `200`，长度 `20872903`，带 `Accept-Ranges: bytes`。 |
| 3 | ✅ | 音频端点返回 `200`，长度 `2731668`，与视频轨不同。 |
| 4 | ✅ | `BV1ZZZZZZZZZ` 视频端点返回 `404`。 |
| 5 | ✅ | `invalid` 视频端点返回 `404`。 |
| 6 | ✅ | 移动端搜索弹窗选择 Bilibili 后，`Audio / Video` 切换器可见。UI 探针记录 `video-mode-count: 1`。搜索结果使用了 `/api/search/bilibili/**` fixture。 |
| 7 | ⏭ | 本轮没有逐一切换网易云、QQ、SoundCloud 并记录隐藏状态。 |
| 8 | ⏭ | 选择视频模式后的刷新持久化没有形成独立复测证据。 |
| 9 | ✅ | `430×932` 移动端上下文可打开 Bilibili 搜索和视频模式。 |
| 10 | ✅ | 入队并播放后出现视频元素，实际地址为 `/api/bilibili/video/BV1GJ411x7h7`。桌面为 `320×180`；修复后手机布局为 `220×124`（`min(52vw, 220px)` 宽，16:9）。 |
| 11 | ✅ | 视频元素 `paused: false`、`readyState: 4`，约 5.5 秒时 `currentTime` 仍在前进，画面轨已真实加载。 |
| 12 | ✅ | 音频元素同时 `paused: false`、`readyState: 4`，约 5.7 秒时 `currentTime` 与视频轨同步前进。音频元素 `muted: false`，视频元素 `muted: true`。 |
| 13 | ✅ | 后端 Range 透传已通过，浏览器请求记录出现视频 `200` 和音频 `206`。实际拖动视频控件的浏览器操作未独立完成。 |
| 14 | ✅ | **修复后通过。** 移动端 `430×932` 与 `390×844` 下真实点击可见的 `Pause` 按钮均成功：视频 `paused: true`、音频 `paused: true`，两者 `currentTime` 同步停在同一位置。修复前该点击被 `<video>` 拦截而超时。 |
| 15 | ⏭ | 没有完成切换到非 Bilibili 下一首后的面板清理复测。 |
| 16 | ⏭ | 没有完成「听音频」模式入队 Bilibili 后确认不挂载视频面板的独立复测。 |
| 17 | ⏭ | 没有建立第二浏览器上下文完成双客户端入队同步。 |
| 18 | ⏭ | 没有完成双客户端暂停同步复测。 |
| 19 | ⏭ | 没有完成双客户端 seek 收敛复测。 |
| 20 | ⏭ | 没有采集双客户端 `playEpoch` 变化证据。 |
| 21 | ⏭ | 不存在 BV 的后端端点已确认返回 `404`，但没有在 UI 中入队并观察错误提示和房间稳定性。 |
| 22 | ✅ | Playwright 中止 `**/api/bilibili/video/**` 后，视频变为 `paused: true`、`error: 4`，同时音频仍 `paused: false`、`readyState: 4`、`currentTime: 6.8`。页面出现 “The video stream could not be played.”。提示文本出现三次，属于次要 UI 重复渲染问题。 |
| 23 | ⏭ | 主动中止 `**/api/bilibili/stream/**` 的脚本未形成可靠结果，未据此判定音频回退行为。 |
| 24 | ✅ | **修复后通过。** 修复后视频面板与 `.player-play-button`、`.mobile-now-playing-progress`、`.mobile-now-playing-controls` 的命中测试全部通过（无遮挡），且面板底边始终在底部导航之上。桌面 `1400×900` 布局无回归。 |
| 25 | ✅ | **修复后通过。** `932×430` 横屏下走**桌面布局**（宽度 ≥ 768 即切换），视频面板保持右下角停靠，与桌面播放控件的**矩形重叠宽度为 0**，且完整落在视口内。 |

## 失败项复现

### 移动端暂停按钮被视频层拦截（已修复）

1. 使用 `430×932` 移动端上下文打开 `http://127.0.0.1:5174`。
2. 登录本地管理员，创建房间。
3. 打开搜索，选择 Bilibili 和「看视频」，使用 fixture 结果入队 `BV1GJ411x7h7`。
4. 等待视频和音频都进入 `readyState: 4`。
5. 点击房间播放器的 `Pause` 按钮。

实际结果是点击超时，Playwright 报告：`<video ... class="native-video-player-host__media"> ... intercepts pointer events`。视频面板截图保存在 [bili-mobile-controls.png](../linkle-web/.tmp/bili-mobile-controls.png)。

### 视频轨失败后的隔离行为

在同样的入队流程中使用 Playwright `route.abort('failed')` 拦截 `**/api/bilibili/video/**`。视频收到媒体错误码 `4` 并暂停，音频仍继续播放。页面显示视频流错误提示，房间音频没有被 `playback.error` 逻辑拖停。

## 修复轮次复测

### 缺陷根因

视频面板用固定定位停靠在右下角：

```css
position: fixed;
right: 16px;
bottom: 96px;
width: 320px;
height: 180px;
```

在 `430×932` 的手机上，这块 `320px` 宽的面板横向覆盖 `x 94..414`，纵向覆盖 `y 656..836`；
而房间的播放按钮位于 `y 800..844`，**两者重叠 36px**。`elementFromPoint` 落在
`<video>` 上，Playwright 因此报告「视频元素拦截 pointer events」。

同一缺陷也存在于 YouTube 的可见视频面板（`VideoEmbedPlayerAdapter.vue` 用了同样的定位），
一旦 YouTube 走「看视频」模式会出现同样的问题。

### 修复内容

面板几何收敛到共享类 `style.css` 的 `.room-video-panel`：

- **桌面**（≥ 768px）：保持右下角停靠，与修复前一致，无回归。
- **手机**（< 768px）：改为停靠**右上角**，宽度 `min(52vw, 220px)`、高度按 16:9，
  避开底部由进度条、传输控件行和标签栏组成的控件区。

同时把「点击播放画面 / 点击启用声音」的手势提示从固定的 `bottom-24` 改为
`.room-video-gesture`，在手机上跟随面板停靠，同样不落在房间控件上。

`z-index` 保持 `30`：高于房间舞台（`z-20`）以免被队列模块遮住，低于弹层（`z-60`）
以免被对话框盖住。

### 复测证据

真实浏览器（`430×932` 与 `390×844`，触摸上下文，真实后端代理）：

| 视口 | 面板 | 播放按钮 | 命中测试 | 真实点击暂停 |
|---|---|---|---|---|
| `430×932` | `x 202..422, y 68..192` | `x 226..270, y 800..844` | 全部 OK | 视频与音频同时 `paused: true`，`currentTime` 同步 |
| `390×844` | `x 179..382, y 68..182` | `x 203..247, y 712..756` | 全部 OK | 视频与音频同时 `paused: true`，`currentTime` 同步 |
| `1400×900`（桌面） | `x 1064..1384, y 624..804` | `x 203..247, y 702..746` | 无重叠 | 未回归 |
| `932×430`（横屏，桌面布局） | `x 596..916, y 154..334` | `x 284..328, y 307..351` | 矩形重叠宽度 `0` | 面板完整在视口内 |

回归测试的有效性已验证：把面板强制改回修复前的几何后，同一套命中测试
立即报告 `.player-play-button`、`.mobile-now-playing-progress`、
`.mobile-now-playing-controls` **三项全部被遮挡**，说明该测试确实能捕获这个缺陷。

修复后的移动端现场截图：[bili-mobile-fixed.png](../linkle-web/.tmp/bili-mobile-fixed.png)。

### 新增的自动化覆盖

| 文件 | 作用 |
|---|---|
| `linkle-web/e2e/z-video-panel.spec.ts` | 3 项 E2E：手机下面板不遮挡房间控件、不越出视口、不覆盖底部导航 |
| `linkle-web/src/components/NativeVideoPlayerAdapter.test.ts` | 断言 Bilibili 面板挂载了共享的 `room-video-panel` 类 |
| `linkle-web/src/components/VideoEmbedPlayerAdapter.test.ts` | 断言 YouTube 面板挂载了共享的 `room-video-panel` 类 |

E2E 断言的是「面板不遮挡控件」这一**行为**，而不是某个具体坐标，
因此面板后续重新布局时测试仍然有效。

## 环境与判读

- 后端使用新构建实例 `18082`。旧实例 `18081` 仍在运行，不能作为本轮视频路由证据。
- Bilibili 搜索接口在本轮返回空结果，因此 UI 搜索结果使用 fixture。入队、播放、视频代理和音频代理仍走真实后端。
- 视频代理、音频代理和媒体错误隔离使用真实服务响应。没有把 fixture 当成媒体数据。
- 本轮没有修改产品代码。`linkle-web/vite.config.ts` 中已有的 `.tmp` watcher 忽略规则用于避免 Chromium profile 锁文件触发 `EBUSY`。
- 修复轮次的复测跑在**构建产物**上（`pnpm build` 后由后端 `STATIC_PATH` 提供），因为 E2E 与 CI 一样跑的是构建产物，而不是 dev server。

## 证据文件

- [bili-video-playback.json](../linkle-web/.tmp/bili-video-playback.json) 记录真实视频和音频元素状态。
- [bili-ui-probe-results.json](../linkle-web/.tmp/bili-ui-probe-results.json) 记录 Bilibili 选择器和视频模式切换器。
- [bili-mobile-controls.png](../linkle-web/.tmp/bili-mobile-controls.png) 记录移动端播放面板现场（**修复前**）。
- [bili-mobile-fixed.png](../linkle-web/.tmp/bili-mobile-fixed.png) 记录修复后的移动端播放面板。
- [handoff-bilibili-video-acceptance.md](handoff-bilibili-video-acceptance.md) 是本轮执行清单和环境说明。

## 后续处理建议

移动端暂停按钮被遮挡的缺陷已修复并有自动化覆盖（第 14、24、25 项通过）。

下一步应补齐**覆盖缺口**，而不是再改产品代码：

1. **双客户端同步**（第 17–20 项）—— 用两个浏览器上下文验证入队、暂停、seek 的同步与 `playEpoch` 只变一次。
2. **音频流主动失败回退**（第 23 项）—— 拦截 `**/api/bilibili/stream/**`，确认画面表现与错误提示符合预期。
3. **浏览器拖动 seek**（第 13 项）—— 真实拖动进度条，确认 Range 透传在浏览器侧生效。
4. **面板生命周期**（第 15、16 项）—— 切到非 Bilibili 下一首后面板消失；「听音频」模式不挂载面板。
5. **重复错误提示**（第 22 项附带）—— 视频失败时错误提示出现三次，可作为独立的小型 UI 清理项处理。
