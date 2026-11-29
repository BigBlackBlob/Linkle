# Phase 1-D 完成状态与下一步决策

**此轮工作周期**：2026-11-29 09:00–15:40（UTC+8）
**选项 C 执行**：2026-11-29 15:45–16:10（UTC+8）

---

## 已完成的工作

### 核心提交

| 提交号 | 信息 | 变更文件数 | 关键特性 |
|-------|------|---------|--------|
| `0b997bb` | feat(realtime): add audio-video stream toggle for YouTube with video-embed panel | 19 | 完整的音/视切换通道 + 前端持久化 + UI |
| `b2c6b51` | docs: add phase1 A/B acceptance guidance and frontend planning notes | 4 | 验收标准与前端规划 |
| `f80d7bdf` | docs(temp-html): add design, audit and handoff HTML artifacts | 26 | 设计方案与决策记录 |
| （选项 C） | refactor(playback): split video playback engines into dedicated adapters | 6+2 新增 | 独立的 `VideoEmbedPlayerAdapter` / `NativeVideoPlayerAdapter` + 共享 IFrame 引擎 |

### Phase 1-D 范围与完成度

#### ✅ 已实现

**后端**
- `preferredStream` 字段在 WebSocket 契约中定义（`enqueue`、`enqueue.album`、`enqueue.playlist`、`enqueue.room-playlist`）
- 后端解析 `preferredStream` 并在 runtime 选择引擎
  - `video-embed` 分配给 YouTube iframe 渲染
  - 无意图时保持原有行为（原生音频播放）
- Contract 已重新生成，Go 类型更新

**前端**
- `streamPreference.ts` 存储用户偏好到 localStorage，键为 `mp_preferred_stream`
- `StreamModeToggle.vue` 组件展示"听音频 / 看视频"开关
  - 仅在 YouTube 处显示（通过 `platformSupportsVideo` 判断）
  - 集成到 SearchModal（桌面）和 MobileSearchView（移动端）
- roomCommandStore 在发出 enqueue 命令时附加 `streamIntent(platform)`

**测试验证**
- `pnpm typecheck` ✅ 通过
- `pnpm test:run` ✅ 284 个测试用例通过（58 文件）
- `pnpm lint` ✅ 0 errors（11 个既有 warning，与本次改动无关）

---

## 选项 C：结构对齐（已执行）

### 改动概览

| 文件 | 变更 | 说明 |
|---|---|---|
| `src/composables/useYouTubeIframeEngine.ts` | **新增** | 抽取 YouTube IFrame API 引擎为共享组合式函数 |
| `src/components/VideoEmbedPlayerAdapter.vue` | **新增** | 可见视频面板，320×180，右下角固定 |
| `src/components/NativeVideoPlayerAdapter.vue` | **新增** | 直链视频引擎，原生 `<video>` |
| `src/components/YouTubePlayerAdapter.vue` | 重构 | 瘦身为隐藏音频通道（1×1），复用共享引擎 |
| `src/components/AudioEngine.vue` | 重构 | 按 `resolvePlaybackEngine()` 分派五路 |
| `src/utils/audioEngine.ts` | 重构 | 新增 `resolvePlaybackEngine()` 与 `PlaybackEngine` 类型 |
| `src/components/VideoEmbedPlayerAdapter.test.ts` | **新增** | 5 个用例：可见面板、房间位置对齐、错误上报、通道互斥、动态切换 |
| `src/components/NativeVideoPlayerAdapter.test.ts` | **新增** | 3 个用例：原生 video 渲染、错误上报、与音频引擎互斥 |
| `src/utils/audioEngine.test.ts` | 扩展 | 新增 `resolvePlaybackEngine` 分派矩阵（6 个用例） |

### 结构对比

**改动前**（单组件内嵌视频面板）：
```
AudioEngine.vue
  └─ YouTubePlayerAdapter.vue   ← 1×1 隐藏音频 + 视频面板切换 (showVideoPanel)
```

**改动后**（按 playerType 显式分派）：
```
AudioEngine.vue
  ├─ VideoEmbedPlayerAdapter.vue    ← 可见视频面板 (320×180)
  │    └─ useYouTubeIframeEngine()  ← 共享引擎
  ├─ NativeVideoPlayerAdapter.vue   ← 直链视频
  ├─ YouTubePlayerAdapter.vue       ← 隐藏音频通道 (1×1)
  │    └─ useYouTubeIframeEngine()  ← 同一个共享引擎
  ├─ SoundCloudPlayerAdapter.vue
  └─ NativeAudioPlayerAdapter.vue
```

### 关键设计决策（已同步到 `phase1-media-source-abstraction-plan.md`）

1. **playEpoch 只在播放中途切换引擎时 bump**
   - 当前只在曲目开始时选一次引擎，播放中不切换，所以 P1-D 没有新增 bump 逻辑。
   - 这是有意设计，不是遗漏。规则已写入计划文档 §「Phase 1-D 的设计决策」。

2. **YouTube IFrame 引擎抽取为共享组合式函数**
   - `youtube-embed`（隐藏音频）与 `video-embed`（可见视频）共用一份引擎实现。
   - 音量、缓冲、错误码映射、播放上报只有一份代码，两条通道不会行为漂移。

3. **嵌入播放器的原生控件保持关闭（`controls: 0`）**
   - 房间时钟对暂停/跳转/播放状态是权威的。
   - 本地 YouTube 控件会与共享状态冲突，因此关闭；视频仍然可见。

4. **`native-video` 分支保留但暂无生产场景**
   - YouTube 是当前唯一支持视频嵌入的平台。
   - 保留该分支，让未来接入直链视频源时不必再改 `AudioEngine.vue` 的分派结构。

5. **`video-embed` 不预热后端音频缓存**
   - `prepareStartedYouTube()` 仅为 `youtube-embed` 预热；iframe 播放不需要后端音频流。

### 已知取舍

| 取舍 | 理由 |
|---|---|
| 视频面板尺寸固定 320×180 | 与改动前一致；响应式尺寸留到 P1-C 前端重写时统一处理 |
| `native-video` 无端到端数据来源 | 目前没有平台会下发该 `playerType`，组件通过单测覆盖其渲染与错误路径 |
| 嵌入式 YouTube 控件关闭 | 见决策 3 |

---

## 与原计划的出入（最终状态）

1. **组件结构**
   - 计划：新增独立的 `VideoEmbedPlayerAdapter.vue` 和 `NativeVideoPlayerAdapter.vue`，在 `AudioEngine.vue` 中加分支
   - 实际：**已按计划对齐**（选项 C 完成）。额外抽出一个共享的 `useYouTubeIframeEngine.ts`，
     因为隐藏音频通道与可见视频通道共用同一套 IFrame 行为，抽取后避免重复实现。

2. **playEpoch bump 决策**
   - 计划提及"播放中途切换引擎时 bump playEpoch"
   - 实际：当前只在曲目开始时选引擎，无中途切换场景
   - 决策：已在 `phase1-ab-acceptance-and-pb2-guidance.md` 与 `phase1-media-source-abstraction-plan.md` 中明确文档化

3. **native-video 分支**
   - 计划框架里有 `native-video` 播放类型
   - 实际：**已按计划创建组件并接入分派**，但当前无平台下发该类型
   - 原因：YouTube 目前唯一支持视频嵌入的平台；保留组件作为未来直链视频源的落点

---

## 工作区状态

**Git 分支**：`NRT-Base`

```
git status:
  2 个未跟踪的 dev 日志（temp-html/mock-backend.log, temp-html/vite-dev.log，不提交）
  docs/phase1d-completion-and-next-steps.md  (已提交)
```

**最新提交**
```
<refactor> refactor(playback): split video playback engines into dedicated adapters
<docs>    docs: record phase 1-D completion and design decisions
f80d7bdf docs(temp-html): add design, audit and handoff HTML artifacts
b2c6b510 docs: add phase1 A/B acceptance guidance and frontend planning notes
0b997bb2 feat(realtime): add audio-video stream toggle for YouTube with video-embed panel
```

---

## 下一步：Phase 1-C（前端 Vue 重写）

P1-D 已完成且结构对齐，重写时按同一套 `playerType` 契约迁移即可：

| 契约值 | 重写后对应的引擎组件 |
|---|---|
| `youtube-embed` | YouTube IFrame（隐藏音频） |
| `video-embed` | YouTube IFrame（可见视频面板） |
| `native-video` | 原生 `<video>` |
| `soundcloud-widget` | SoundCloud Widget |
| `audio` / 未知值 | 原生 `<audio>`（兜底） |

重写时需要一并处理的两件事：
1. 视频面板的响应式尺寸（当前固定 320×180）。
2. `useYouTubeIframeEngine` 的迁移位置（当前在 `composables/`，可能随领域结构一起调整）。

---

## 相关文档

- `phase1-media-source-abstraction-plan.md`：总体规划和设计决策（含 P1-D 决策章节）
- `phase1-ab-acceptance-and-pb2-guidance.md`：P1-A/B 验收、决策文档、前置条件
- Commits: `0b997bb`、`b2c6b51`、`f80d7bdf` + 选项 C 的两个提交
