import host from '@native/vision/host-is-the-only-runtime';

export default {
  title: {
    en: 'A fleet of agents is navigated by project, not as a flat list',
    zh: '面向多 agent 舰队：按工程聚合导航，而不是平铺列表',
  },
  text: {
    en: `The user runs many agents across many projects. What runs on the host (${host}) is presented grouped by the project it works in, so a whole fleet can be taken in at a glance and entered one agent at a time.`,
    zh: `用户在许多工程里同时运行大量 agent。主机上运行的一切（${host}）按其所在工程聚合呈现，整个舰队一屏可览，再逐个进入具体 agent。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-product-thesis-tmux-mirror.md', lines: [19, 19] },
    { file: 'wiki/sources/2026-08-09-two-level-grouping.md', lines: [11, 17] },
    { file: 'wiki/sources/2026-08-09-production-grade-isolation.md', lines: [16, 17] },
  ],
} satisfies Vision;
