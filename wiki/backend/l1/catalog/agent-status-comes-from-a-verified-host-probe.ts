import fleet from '@native/vision/the-fleet-is-navigated-by-project';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "Which agents the menus show, and their status, comes only from a verified host probe",
    zh: "菜单显示哪些 agent 及其状态，只来自经过校验的主机探针",
  },
  text: {
    en: `Realises ${fleet}.

- The daemon refuses to start unless the host probe binary matches the accepted size and checksum.
- Probe rows are joined to panes only by tmux structural identity. A pane whose agent provider the probe cannot identify is left out of the menus; for a recognised agent, an activity or health value the probe cannot read stays unknown.
- The second-level menu stream scans only while someone is subscribed and pushes a frame only when that subscriber's view changed.`,
    zh: `落实 ${fleet}。

- 除非主机探针二进制与认可的大小和校验和一致，否则守护进程拒绝启动。
- 探针结果只按 tmux 结构身份与面板关联。探针无法识别 agent 提供方的面板不会出现在菜单中；对已识别的 agent，探针读不出的活动或健康值保持未知。
- 二级菜单流只在有订阅者时扫描，且只在该订阅者看到的内容变化时推送。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-production-grade-isolation.md', lines: [21, 23] },
  ],
} satisfies L1;
