import parent from '@native/backend/l1/daemon/the-daemon-runs-once-per-state-directory-and-serves-lan-and-tailnet';
import scenario from '@native/backend/e2e/e2e-daemon-a-second-daemon-is-refused-and-a-signal-frees-the-port';
import t0 from '@repo/server/internal/config/config_test.go';

export default {
  semanticStatus: 'requirement',
  folded: 'folded/settings-come-from-flags-then-environment-then-defaults.md',
  title: {
    en: 'Every daemon setting resolves from an explicit flag, then its environment variable, then a fixed default, and a malformed number stops the start',
    zh: '守护进程的每个设置依次取显式参数、对应环境变量、固定默认值，数值格式错误则启动失败',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- The daemon's argument list (empty means all defaults) and the process environment. There is no configuration file.
- Settings, each as flag / environment variable / default: \`-listen\` / \`AGENTMIRROR_LISTEN\` / \`0.0.0.0:9900\`; \`-qr-listen\` / \`AGENTMIRROR_QR_LISTEN\` / empty; \`-log-level\` / \`AGENTMIRROR_LOG_LEVEL\` / \`info\`; \`-token\` / \`AGENTMIRROR_TOKEN\` / empty; \`-host\` / \`AGENTMIRROR_HOST\` / empty; \`-upload-dir\` / \`AGENTMIRROR_UPLOAD_DIR\` / empty; \`-state-dir\` / \`AGENTMIRROR_STATE_DIR\` / empty; \`-retain-pane-size\` / \`AGENTMIRROR_RETAIN_PANE_SIZE\` / \`false\`; \`-max-upload-bytes\` / \`AGENTMIRROR_MAX_UPLOAD_BYTES\` / \`20971520\`; \`-max-input-bytes\` / \`AGENTMIRROR_MAX_INPUT_BYTES\` / \`1048576\`; \`-list-interval\` / \`AGENTMIRROR_LIST_INTERVAL\` / \`2s\`.
- The tailnet key comes only from \`TS_AUTHKEY\`; it has no flag.

**State / Branches**
- A flag given on the command line wins over its environment variable, whatever the variable holds.
- No flag, variable present: the variable's value is used. For the three numeric and duration settings an empty variable counts as absent and the default applies; for the other settings an empty variable is taken as the empty value.
- Neither present: the default applies.
- \`-ts-authkey\` is an unknown flag and is refused like any other unknown flag.
- \`-qr-listen\` is accepted and appears in the startup log as \`qr_listen\`, but no listener serves it.
- A \`-log-level\` other than \`debug\`, \`warn\` or \`error\` runs at \`info\`; it is not an error.

**Boundary Rules**
- \`-max-upload-bytes\` and \`-max-input-bytes\` parse as base-10 integers; \`0\` is accepted and means the server default downstream; a negative value or non-digits is an error.
- \`-list-interval\` parses as a Go duration such as \`750ms\`; \`0\` is accepted, a negative or unparsable value is an error.
- \`-retain-pane-size\` and its variable parse as a Go boolean; anything else is an error.

**Expected Output / Refusal**
- With no flags and the variables for token, upload directory, both byte caps and list interval set empty: token empty, upload directory empty, upload cap \`20971520\`, input cap \`1048576\`, list interval \`2s\`.
- \`AGENTMIRROR_MAX_UPLOAD_BYTES=999\` with \`-max-upload-bytes 12345\` yields \`12345\`.
- \`AGENTMIRROR_TOKEN=env-token\` and \`AGENTMIRROR_LIST_INTERVAL=750ms\` with no flags yield \`env-token\` and 750 ms.
- \`TS_AUTHKEY\` empty yields no key; \`TS_AUTHKEY=tskey-from-env\` yields that key.
- Refused with an error, after which the daemon logs \`failed to load config\` and exits 1: \`-ts-authkey forbidden-argv-value\`; \`-max-upload-bytes notanumber\` (text \`config: max-upload-bytes: invalid value "notanumber"\`); \`-max-upload-bytes -5\` (text \`config: max-upload-bytes: must be >= 0, got -5\`); \`-list-interval notaduration\`.

**Primary witness**: TestDefaults, TestFlagWinsOverEnv, TestEnvFallback, TestTSAuthKeyResolution and TestInvalidNumericRejected, GREEN in both ledger runs.

**Evidence outside the native graph**: the log-level fallback, the boolean parse and the empty-variable rule for string settings have no test; the exit code after a refused configuration belongs to the startup contract of this area.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 守护进程的参数列表（为空即全部取默认值）与进程环境变量。没有配置文件。
- 各设置依次为参数 / 环境变量 / 默认值：\`-listen\` / \`AGENTMIRROR_LISTEN\` / \`0.0.0.0:9900\`；\`-qr-listen\` / \`AGENTMIRROR_QR_LISTEN\` / 空；\`-log-level\` / \`AGENTMIRROR_LOG_LEVEL\` / \`info\`；\`-token\` / \`AGENTMIRROR_TOKEN\` / 空；\`-host\` / \`AGENTMIRROR_HOST\` / 空；\`-upload-dir\` / \`AGENTMIRROR_UPLOAD_DIR\` / 空；\`-state-dir\` / \`AGENTMIRROR_STATE_DIR\` / 空；\`-retain-pane-size\` / \`AGENTMIRROR_RETAIN_PANE_SIZE\` / \`false\`；\`-max-upload-bytes\` / \`AGENTMIRROR_MAX_UPLOAD_BYTES\` / \`20971520\`；\`-max-input-bytes\` / \`AGENTMIRROR_MAX_INPUT_BYTES\` / \`1048576\`；\`-list-interval\` / \`AGENTMIRROR_LIST_INTERVAL\` / \`2s\`。
- tailnet 密钥只来自 \`TS_AUTHKEY\`，没有对应参数。

**状态与分支**
- 命令行上给出的参数优先于对应环境变量，不论变量取什么值。
- 没有参数、变量存在：使用变量的值。三个数值与时长设置在变量为空时视同不存在，取默认值；其余设置把空变量当作空值使用。
- 两者都没有：取默认值。
- \`-ts-authkey\` 是未知参数，与其他未知参数一样被拒绝。
- \`-qr-listen\` 会被接受，并以 \`qr_listen\` 出现在启动日志中，但没有任何监听器使用它。
- \`-log-level\` 取 \`debug\`、\`warn\`、\`error\` 以外的值时以 \`info\` 运行，不算错误。

**边界约束**
- \`-max-upload-bytes\` 与 \`-max-input-bytes\` 按十进制整数解析；\`0\` 被接受，表示下游使用服务器默认值；负数或非数字是错误。
- \`-list-interval\` 按 Go 时长语法解析，如 \`750ms\`；\`0\` 被接受，负数或无法解析是错误。
- \`-retain-pane-size\` 及其变量按 Go 布尔值解析，其他取值是错误。

**预期输出与拒收条件**
- 不给参数、把令牌、上传目录、两个字节上限与列表间隔的变量都设为空：令牌为空、上传目录为空、上传上限 \`20971520\`、输入上限 \`1048576\`、列表间隔 \`2s\`。
- \`AGENTMIRROR_MAX_UPLOAD_BYTES=999\` 加 \`-max-upload-bytes 12345\` 得到 \`12345\`。
- 不给参数、\`AGENTMIRROR_TOKEN=env-token\` 与 \`AGENTMIRROR_LIST_INTERVAL=750ms\` 得到 \`env-token\` 与 750 毫秒。
- \`TS_AUTHKEY\` 为空则没有密钥；\`TS_AUTHKEY=tskey-from-env\` 得到该密钥。
- 以下输入以错误拒绝，随后守护进程记录 \`failed to load config\` 并以 1 退出：\`-ts-authkey forbidden-argv-value\`；\`-max-upload-bytes notanumber\`（文本 \`config: max-upload-bytes: invalid value "notanumber"\`）；\`-max-upload-bytes -5\`（文本 \`config: max-upload-bytes: must be >= 0, got -5\`）；\`-list-interval notaduration\`。

**主见证**：TestDefaults、TestFlagWinsOverEnv、TestEnvFallback、TestTSAuthKeyResolution 与 TestInvalidNumericRejected，两次账本运行中均为绿。

**原生图谱之外的证据**：日志级别回退、布尔解析以及字符串设置的空变量规则都没有测试；配置被拒后的退出码属于本域的启动契约。`,
  },
  scripts: [t0],
} satisfies L2;
