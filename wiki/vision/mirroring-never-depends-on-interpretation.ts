export default {
  title: {
    en: 'Mirroring never depends on understanding the agent',
    zh: '镜像从不依赖对 agent 的理解',
  },
  text: {
    en: 'Showing a terminal and typing into it work for any CLI and do not break when a CLI changes. Anything that interprets a particular agent is a separate layer: when it cannot tell, it says unknown, and mirroring and input stay fully usable.',
    zh: '显示终端与向终端输入对任何 CLI 都成立，不会因 CLI 升级而坏。凡是理解某个具体 agent 的能力都属于独立的一层：判断不出就降级为未知，镜像与输入始终完全可用。',
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-production-grade-isolation.md', lines: [19, 23] },
  ],
} satisfies Vision;
