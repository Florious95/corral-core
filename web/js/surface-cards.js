import { validateCard, validateAnswers, requireSurface } from './surface-protocol.js';

const text = (node, value) => { const s = String(value ?? ''); if (node.textContent !== s) node.textContent = s; };
const node = (doc, tag, label = '', className = '') => { const n = doc.createElement(tag); n.className = className; text(n, label); return n; };
const testId = (n, id) => { n.dataset.testid = id; return n; };
const button = (doc, label, action, id) => {
  const n = node(doc, 'button', label); n.type = 'button'; if (id) testId(n, id); n.addEventListener('click', action); return n;
};
const preview = s => [...s].length <= 240 ? s : '…' + [...s].slice(-240).join('');
const editable = (card, p) => p.editable === true && !p.pendingOperation && card.body.state === 'pending' && Number.isFinite(p.calibratedHostTime) && p.calibratedHostTime < Date.parse(card.body.expires_at);
const unavailable = p => p.pendingOperation ? '正在核对，结果未确认' : p.unavailableReason || '只读；尚未取得当前写入权限';
const statuses = { queued: '等待执行', running: '执行中', succeeded: '成功', failed: '失败', cancelled: '已取消', unknown: '结果未知', streaming: '思考中', completed: '思考完成', interrupted: '已中断' };

/** Exact hunk line coordinates; no synthesized file positions or language AST claims. */
export function numberedDiffLines(hunk) {
  let old = hunk.old_start, current = hunk.new_start;
  return hunk.lines.map(line => ({ ...line, oldLine: line.kind === 'add' ? null : old++, newLine: line.kind === 'remove' ? null : current++ }));
}
export function pairedDiffLines(lines) {
  const pairs = []; let at = 0;
  while (at < lines.length) {
    if (lines[at].kind === 'context') { pairs.push([lines[at], lines[at++]]); continue; }
    const removed = [], added = [];
    while (at < lines.length && lines[at].kind !== 'context') { const line = lines[at++]; (line.kind === 'remove' ? removed : added).push(line); }
    for (let i = 0; i < Math.max(removed.length, added.length); i++) pairs.push([removed[i] ?? null, added[i] ?? null]);
  }
  return pairs;
}

/** Stateful DOM identity, stateless business logic: stable controls survive ordinary revisions.
 * @contract Card/presentation are immutable caller-owned facts; emit receives user intents only.
 * @inv No innerHTML, timers, fetch, socket, automatic approval, or operation IDs; destroy releases DOM.
 */
export class RichCard {
  constructor({ card, presentation = {}, onIntent, document = globalThis.document }) {
    requireSurface(document && typeof onIntent === 'function', 'CARD_DOM_CONFIGURATION');
    this.doc = document; this.onIntent = onIntent; this.destroyed = false;
    this.element = node(document, 'section', '', 'surface-card');
    this.header = node(document, 'header'); this.title = node(document, 'strong'); this.status = node(document, 'span', '', 'surface-status');
    this.status.setAttribute('role', 'status');
    this.toggle = button(document, '展开', () => this.emit({ type: 'toggle' }));
    this.summary = node(document, 'p', '', 'surface-summary'); this.collapsed = node(document, 'p', '', 'surface-preview');
    this.body = node(document, 'div', '', 'surface-body'); this.notice = node(document, 'p', '', 'surface-warning');
    this.header.append(this.title, this.status, this.toggle); this.element.append(this.header, this.summary, this.collapsed, this.body, this.notice);
    this.update(card, presentation);
  }
  emit(intent) { if (!this.destroyed) this.onIntent(intent); }
  resource(label, resource) {
    const b = button(this.doc, label, () => { const blob = resource(); if (blob) this.emit({ type: 'read-resource', blob }); });
    this.body.append(b); return b;
  }
  update(card, presentation = {}) {
    validateCard(card);
    if (this.card) requireSurface(card.card_id === this.card.card_id && card.session_id === this.card.session_id && card.locator === this.card.locator, 'CARD_DOM_IDENTITY');
    const changedType = this.card?.type !== card.type;
    this.card = card; this.presentation = presentation;
    testId(this.element, `surface-card-${card.card_id}`); testId(this.toggle, `surface-toggle-${card.card_id}`); testId(this.status, `surface-status-${card.card_id}`);
    text(this.toggle, presentation.expanded ? '收起' : '展开'); this.toggle.setAttribute('aria-expanded', String(!!presentation.expanded));
    this.body.hidden = !presentation.expanded;
    text(this.summary, card.summary); text(this.notice, presentation.validationMessage || '');
    this.collapsed.hidden = card.type !== 'ThinkingCard' || !!presentation.expanded;
    if (changedType) {
      const hadFocus = this.body.contains(this.doc.activeElement);
      this.body.replaceChildren(); this.updateBody = this.buildBody(card.type);
      if (hadFocus) { this.toggle.focus(); text(this.notice, '卡片类型已更新；旧操作未自动提交。'); }
    }
    this.updateBody();
  }
  buildBody(type) {
    const d = this.doc;
    if (type === 'ThinkingCard') {
      const content = node(d, 'pre', '', 'surface-text'); const hint = node(d, 'p'); this.body.append(content, hint);
      const read = this.resource('读取完整公开正文', () => this.card.body.content_resource);
      return () => {
        const b = this.card.body, p = this.presentation;
        text(this.title, '公开思考');
        let timing = '';
        const end = b.ended_at === null ? p.calibratedHostTime : Date.parse(b.ended_at);
        if (Number.isFinite(end) && end >= Date.parse(b.started_at)) timing = ` · 主机记录 ${Math.floor((end - Date.parse(b.started_at)) / 1000)}s${b.state === 'streaming' ? '（实时）' : ''}`;
        text(this.status, (statuses[b.state] || b.state) + timing); text(this.collapsed, preview(b.text_preview)); text(content, b.text_preview);
        text(hint, b.preview_complete ? '' : '当前仅为预览'); read.hidden = b.preview_complete; read.disabled = !b.content_resource;
      };
    }
    if (type === 'ToolExecutionCard') {
      const loader = node(d, 'div', '', 'surface-loader'); loader.setAttribute('aria-label', '正在等待执行结果');
      const inputLabel = node(d, 'h4', '输入预览'), input = node(d, 'pre');
      const outputLabel = node(d, 'h4', '返回值预览'), output = node(d, 'pre'); const exit = node(d, 'p'); const resources = node(d, 'div');
      this.body.append(loader, inputLabel, input, outputLabel, output, exit, resources);
      const links = new Map();
      return () => {
        const b = this.card.body; text(this.title, b.tool_name); text(this.status, statuses[b.status]); text(input, b.input_preview); text(output, b.output_preview);
        text(exit, b.exit_code === null ? '' : `退出码：${b.exit_code}`);
        loader.hidden = !this.presentation.activeVisible || !this.presentation.expanded || !['queued', 'running'].includes(b.status);
        const paths = new Set(b.resources.map(r => r.path));
        for (const [path, link] of links) if (!paths.has(path)) { link.remove(); links.delete(path); }
        b.resources.forEach((r, i) => {
          if (!links.has(r.path)) { const link = button(d, `读取原始资源 ${i + 1}`, () => { const blob = this.card.body.resources.find(b => b.path === r.path); if (blob) this.emit({ type: 'read-resource', blob }); }); resources.append(link); links.set(r.path, link); }
        });
      };
    }
    if (type === 'QuestionnaireCard') {
      const intro = node(d, 'p'), form = node(d, 'div'), error = node(d, 'p', '', 'surface-warning'); const controls = node(d, 'div', '', 'surface-controls');
      const send = decision => { if (editable(this.card, this.presentation)) this.emit({ type: decision }); };
      const submit = button(d, '提交', () => send('submit'), `surface-submit-${this.card.card_id}`);
      const skip = button(d, '跳过', () => send('skip'));
      const cancel = button(d, '取消问卷', () => send('cancel'), `surface-cancel-${this.card.card_id}`);
      controls.append(submit, skip, cancel);
      this.body.append(intro, form, error, controls, node(d, 'p', '此问卷仅支持列出的选项。需要补充文字？取消问卷后作为普通消息发送。'));
      const questions = new Map();
      return () => {
        const b = this.card.body, p = this.presentation, canEdit = editable(this.card, p);
        text(this.title, '选择问卷'); text(this.status, `${b.state} · 原生送达：${b.native_delivery}`); text(intro, b.intro);
        const advertised = new Set(b.questions.map(q => q.question_id));
        for (const [id, entry] of questions) if (!advertised.has(id)) { if (entry.el.contains(d.activeElement)) this.toggle.focus(); entry.el.remove(); questions.delete(id); }
        b.questions.forEach(q => {
          let entry = questions.get(q.question_id);
          if (!entry) { const el = testId(node(d, 'fieldset'), `surface-question-${q.question_id}`), legend = node(d, 'legend'); el.append(legend); form.append(el); entry = { el, legend, options: new Map() }; questions.set(q.question_id, entry); }
          text(entry.legend, q.prompt + (q.required ? '（必答）' : '（可选）'));
          const ids = new Set(q.options.map(o => o.option_id));
          for (const [id, opt] of entry.options) if (!ids.has(id)) { if (opt.el.contains(d.activeElement)) this.toggle.focus(); opt.el.remove(); entry.options.delete(id); }
          const picks = b.state === 'pending' ? p.answers?.[q.question_id] || [] : b.answers.find(a => a.question_id === q.question_id)?.option_ids || [];
          q.options.forEach(o => {
            let opt = entry.options.get(o.option_id);
            if (!opt) {
              const el = node(d, 'label', '', 'surface-option'), input = testId(node(d, 'input'), `surface-option-${q.question_id}-${o.option_id}`), label = node(d, 'span');
              input.addEventListener('change', () => { if (editable(this.card, this.presentation)) this.emit({ type: 'select', questionId: q.question_id, optionId: o.option_id }); });
              el.append(input, label); entry.el.append(el); opt = { el, input, label }; entry.options.set(o.option_id, opt);
            }
            opt.input.type = q.allow_multiple ? 'checkbox' : 'radio'; opt.input.name = `${this.card.card_id}-${q.question_id}`;
            opt.input.checked = picks.includes ? picks.includes(o.option_id) : picks.has(o.option_id); opt.input.disabled = !canEdit; text(opt.label, o.label);
          });
        });
        let valid = true;
        try { validateAnswers(b.questions, b.questions.map(q => ({ question_id: q.question_id, option_ids: [...(p.answers?.[q.question_id] || [])] }))); } catch { valid = false; }
        submit.disabled = !canEdit || !valid; skip.disabled = cancel.disabled = !canEdit;
        controls.hidden = b.state !== 'pending'; text(error, b.state === 'pending' ? (!canEdit ? unavailable(p) : !valid ? '请完成必答题，并仅选择列出的选项。' : '') : '');
      };
    }
    if (type === 'ApprovalDialog') {
      const scope = node(d, 'pre', '', 'surface-text'), hint = node(d, 'p'), controls = node(d, 'div', '', 'surface-controls');
      const send = type => { if (editable(this.card, this.presentation)) this.emit({ type }); };
      const deny = button(d, '拒绝', () => send('deny'), `surface-deny-${this.card.card_id}`), allow = button(d, '仅允许一次', () => send('allow-once'), `surface-allow-${this.card.card_id}`);
      controls.append(deny, allow); this.body.append(scope, node(d, 'p', '仅本次批准。决定被记录不等于原生执行已完成。'), hint, controls);
      return () => { text(this.title, '操作审批'); text(this.status, this.card.body.state); text(scope, this.card.body.scope_text); const can = editable(this.card, this.presentation); allow.disabled = deny.disabled = !can; text(hint, can ? '' : unavailable(this.presentation)); };
    }
    if (type === 'FallbackRawCard') {
      const raw = node(d, 'pre', '', 'surface-text'), hint = node(d, 'p');
      const copy = button(d, '复制当前预览', () => this.emit({ type: 'copy-preview' }), `surface-copy-raw-${this.card.card_id}`);
      this.body.append(raw, copy, hint); const read = this.resource('读取完整原始数据（非预览）', () => this.card.raw_resource);
      return () => { const b = this.card.body; text(this.title, b.provider_type); text(this.status, b.reason); text(raw, b.text_preview); read.disabled = !this.card.raw_resource; text(hint, this.card.raw_resource ? '原始资源需按需读取与校验。' : '完整原始资源不可得；仅保留当前可披露预览。'); };
    }
    if (type === 'ArtifactCard') {
      const description = node(d, 'p'); this.body.append(description, node(d, 'p', '授权资源按需读取并校验；不自动打开或执行。'));
      this.resource('读取/下载资源', () => this.card.body.resource);
      return () => { const b = this.card.body; text(this.title, b.filename); text(this.status, `${b.resource.media_type} · ${b.resource.size} bytes`); text(description, b.description); };
    }
    // File/hunk summaries are bounded; only one selected hunk (<=200 lines) is materialized.
    const files = node(d, 'div'), rendered = node(d, 'div', '', 'surface-diff'), warning = node(d, 'p');
    const layout = button(d, '切换统一/双栏差异', () => this.emit({ type: 'toggle-diff-layout' })); this.body.append(files, layout, rendered, warning);
    const read = this.resource('读取完整补丁', () => this.card.body.diff_resource); const entries = new Map();
    let previousRender = '';
    return () => {
      const b = this.card.body, p = this.presentation; text(this.title, `文件差异 · ${b.files.length} 个文件`); text(this.status, b.truncated ? '预览已截断' : '结构化补丁');
      const paths = new Set(b.files.map(f => f.path));
      for (const [path, e] of entries) if (!paths.has(path)) { if (e.el.contains(d.activeElement)) this.toggle.focus(); e.el.remove(); entries.delete(path); }
      b.files.forEach((f, index) => {
        let entry = entries.get(f.path);
        if (!entry) { const el = node(d, 'div'), title = button(d, '', () => this.emit({ type: 'open-diff', file: this.card.body.files.findIndex(x => x.path === f.path), hunk: null })), hunks = node(d, 'div'); el.append(title, hunks); files.append(el); entry = { el, title, hunks }; entries.set(f.path, entry); }
        text(entry.title, `${f.status} · ${f.old_path ? f.old_path + ' → ' : ''}${f.path}`);
        entry.hunks.hidden = p.openDiffFile !== index;
        // Hunk buttons stay mounted while their file/revision streams.
        while (entry.hunks.children.length > f.hunks.length) entry.hunks.lastChild.remove();
        f.hunks.forEach((h, i) => {
          if (!entry.hunks.children[i]) entry.hunks.append(button(d, '', () => this.emit({ type: 'open-diff', file: this.card.body.files.findIndex(x => x.path === f.path), hunk: i })));
          text(entry.hunks.children[i], `@@ -${h.old_start},${h.old_lines} +${h.new_start},${h.new_lines} @@`);
        });
      });
      const h = b.files[p.openDiffFile]?.hunks[p.openDiffHunk];
      const signature = JSON.stringify([h || null, !!p.preferUnifiedDiff]);
      if (signature !== previousRender) {
        previousRender = signature; rendered.replaceChildren(); rendered.classList.toggle('surface-unified-only', !!p.preferUnifiedDiff);
        if (h) {
          const lines = numberedDiffLines(h), unified = node(d, 'div', '', 'surface-unified'), split = node(d, 'div', '', 'surface-split');
          const cell = (line, oldOnly = false, newOnly = false) => {
            const el = node(d, 'div', '', `surface-diff-line surface-${line?.kind || 'context'}`);
            if (!newOnly) el.append(node(d, 'span', line?.oldLine ?? '', 'surface-line-number'));
            if (!oldOnly) el.append(node(d, 'span', line?.newLine ?? '', 'surface-line-number'));
            el.append(node(d, 'code', line ? `${line.kind === 'add' ? '+' : line.kind === 'remove' ? '-' : ' '} ${line.text}` : ' ')); return el;
          };
          for (const line of lines) unified.append(cell(line));
          for (const [old, current] of pairedDiffLines(lines)) { const pair = node(d, 'div', '', 'surface-diff-pair'); pair.append(cell(old, true), cell(current, false, true)); split.append(pair); }
          rendered.append(unified, split);
        }
      }
      text(warning, b.truncated ? '以上不是完整补丁；完整来源需另行读取。' : ''); read.disabled = !b.diff_resource;
    };
  }
  destroy() { this.destroyed = true; this.element.remove(); this.onIntent = () => {}; }
}
