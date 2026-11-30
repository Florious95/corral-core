import parent from '@native/backend/l1/daemon/the-daemon-runs-once-per-state-directory-and-serves-lan-and-tailnet';
import scenario from '@native/backend/e2e/e2e-daemon-a-second-daemon-is-refused-and-a-signal-frees-the-port';
import t0 from '@repo/server/cmd/agentmirrord/pidfile_test.go';

export default {
  semanticStatus: 'requirement',
  title: {
    en: 'A second daemon that points at a state directory whose lock file is held is refused before it opens any listener, while a stale lock file never blocks a start',
    zh: '指向锁文件已被持有的状态目录的第二个守护进程在打开任何监听器之前即被拒绝，而残留的锁文件从不阻碍启动',
  },
  text: {
    en: `Refines ${parent} and answers ${scenario}.

**Trigger / Input**
- A daemon start, after the configuration is loaded and the status-probe capability is verified.
- The state directory: the value of \`-state-dir\` / \`AGENTMIRROR_STATE_DIR\` when it is not blank after trimming spaces, otherwise \`agentmirror\` under the user configuration directory.
- The lock file \`agentmirrord.pid\` inside that directory.

**State / Branches**
- State directory missing: it is created with mode \`0700\`.
- Lock file absent, or present with any content (for example a dead pid \`999999999\`) and not locked: the daemon takes an exclusive, non-blocking lock on it, truncates it and writes its own pid followed by a newline; a newly created file has mode \`0600\`.
- Lock currently held by another open handle, in this or another process: the attempt is refused with the text \`another agentmirrord instance is already running (lock held: <path>)\`; the daemon logs \`single-instance guard refused startup\` and exits 1.
- After the holder releases the lock (or dies, which the kernel treats as a release), the next attempt succeeds.
- Failure to create the directory, open, lock, truncate or write the file: an error that names the path; the daemon exits 1.

**Boundary Rules**
- Liveness is decided by the lock alone; the pid written into the file is informational and is never checked against running processes.
- The lock is held for the daemon's whole life and released on exit.
- The guard is per state directory: two daemons given different state directories both start.
- The guard runs before the token, the host identity and every listener.

**Expected Output / Refusal**
- First attempt on an empty directory: returns the lock file path and a release action; the file is not empty.
- Second attempt while the first holds the lock: an error whose text contains \`already running\`.
- Attempt after release: succeeds.
- Attempt on a directory whose lock file holds \`999999999\` and is not locked: succeeds.

**Primary witness**: TestPidfileAcquireRejectWhileHeld, TestPidfileAcquireOverwritesStalePid and TestPidfileWritesOwnPid, GREEN in both ledger runs. The last one asserts only that the file is not empty, not that it holds the daemon's pid. That a second real process exits non-zero is shown by the white-box journey named in the scenario.`,
    zh: `细化 ${parent}，回答 ${scenario}。

**触发与输入**
- 一次守护进程启动，发生在配置加载完毕、状态探针能力校验通过之后。
- 状态目录：\`-state-dir\` / \`AGENTMIRROR_STATE_DIR\` 去掉首尾空格后不为空时取该值，否则取用户配置目录下的 \`agentmirror\`。
- 该目录下的锁文件 \`agentmirrord.pid\`。

**状态与分支**
- 状态目录不存在：以 \`0700\` 权限创建。
- 锁文件不存在，或存在且内容任意（例如已死进程号 \`999999999\`）但未被加锁：守护进程对它加独占、非阻塞锁，清空后写入自己的进程号加换行；新建的文件权限为 \`0600\`。
- 锁正被本进程或其他进程的另一个打开句柄持有：本次尝试被拒绝，文本为 \`another agentmirrord instance is already running (lock held: <path>)\`；守护进程记录 \`single-instance guard refused startup\` 并以 1 退出。
- 持有者释放锁（或进程死亡，内核视同释放）后，下一次尝试成功。
- 创建目录、打开、加锁、清空或写入文件失败：返回含路径的错误，守护进程以 1 退出。

**边界约束**
- 是否存活只由锁决定；写进文件的进程号仅供查看，从不与运行中的进程核对。
- 锁在守护进程整个生命周期内持有，退出时释放。
- 守卫按状态目录生效：给定不同状态目录的两个守护进程都能启动。
- 守卫先于令牌、主机身份和所有监听器执行。

**预期输出与拒收条件**
- 在空目录上第一次尝试：返回锁文件路径与一个释放动作；文件非空。
- 第一次持锁期间的第二次尝试：错误文本包含 \`already running\`。
- 释放后的尝试：成功。
- 锁文件内容为 \`999999999\` 且未加锁的目录上的尝试：成功。

**主见证**：TestPidfileAcquireRejectWhileHeld、TestPidfileAcquireOverwritesStalePid 与 TestPidfileWritesOwnPid，两次账本运行中均为绿。最后一个只断言文件非空，不断言其中是守护进程的进程号。第二个真实进程以非零状态退出这一点由场景中点名的白盒旅程证明。`,
  },
  scripts: [t0],
} satisfies L2;
