import isolation from '@native/vision/mirroring-never-depends-on-interpretation';
import fleet from '@native/vision/the-fleet-is-navigated-by-project';

export default {
  semanticStatus: 'requirement',
  title: {
    en: "Agent status shown in menus comes only from a verified host probe and is kept apart from mirroring",
    zh: "菜单中显示的 agent 状态只来自经过校验的主机探针，并与镜像隔离",
  },
  text: {
    en: `Realises ${isolation}, ${fleet}.

- The daemon runs a host probe whose binary must match the accepted size and checksum before any of its output is used.
- Rows are joined to panes only by tmux structural identity; a pane the probe cannot classify keeps an unknown status, and the terminal mirror and input stay usable either way.
- The second-level menu stream scans only while someone is subscribed and pushes a frame only when that subscriber's view changed.`,
    zh: `落实 ${isolation}、${fleet}。

- 守护进程运行一个主机探针，其二进制必须与认可的大小和校验和一致，输出才会被使用。
- 探针结果只按 tmux 结构身份与面板关联；探针无法判定的面板保持未知状态，无论如何终端镜像与输入都保持可用。
- 二级菜单流只在有订阅者时扫描，且只在该订阅者看到的内容变化时推送。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-production-grade-isolation.md', lines: [21, 23] },
  ],
} satisfies L1;
