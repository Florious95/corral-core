import fleet from '@native/vision/the-fleet-is-navigated-by-project';

export default {
  title: {
    en: 'Agents call the user when they need them',
    zh: 'agent 需要人时主动叫人',
  },
  text: {
    en: `On the phone the user does not watch screens; an agent that needs attention reaches them, including while the app is in the background. For a fleet (${fleet}) this is what makes many agents manageable.`,
    zh: `在手机上用户不是盯着屏幕；需要人注意的 agent 会主动找到用户，App 在后台时也一样。对舰队（${fleet}）来说，这正是管理大量 agent 的关键。`,
  },
  sources: [
    { file: 'wiki/sources/2026-08-09-conversation-four-standards.md', lines: [16, 17] },
    { file: 'wiki/sources/2026-08-09-stateless-client.md', lines: [17, 17] },
  ],
} satisfies Vision;
