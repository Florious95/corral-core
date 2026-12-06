use nodeprobe::classify::BackgroundTasks;
use nodeprobe::{probe, SocketSpec, SCHEMA_VERSION};
use std::fs;
use std::os::unix::fs::PermissionsExt;
use std::path::Path;
use std::process::Command;

#[test]
fn antigravity_process_is_identified_without_claiming_activity() {
    let root = std::env::temp_dir().join(format!("nodeprobe-antigravity-{}", std::process::id()));
    fs::create_dir_all(&root).unwrap();
    for (name, script) in [
        ("tmux", "#!/bin/sh\n[ \"$1\" = -S ] && [ \"$3\" = list-panes ] || exit 2\nprintf 'sess\\0370\\037antigravity\\037%%9\\03710\\037antigravity\\037MacBook-Pro.local\\037/tmp/project\\n'\n"),
        ("ps", "#!/bin/sh\n[ \"$1\" = -axo ] && [ \"$2\" = pid=,ppid=,stat=,comm= ] || exit 2\nprintf '10 1 Ss /bin/zsh\\n11 10 S+ antigravity\\n'\n"),
    ] {
        let path = root.join(name);
        fs::write(&path, script).unwrap();
        fs::set_permissions(path, fs::Permissions::from_mode(0o755)).unwrap();
    }
    // A fresh child avoids process-global env/OnceLock interference with the
    // missing-corpus fixture below and cannot touch a real tmux or ps.
    let fixtures = Path::new(env!("CARGO_MANIFEST_DIR")).join("fixtures");
    let output = Command::new(env!("CARGO_BIN_EXE_nodeprobe"))
        .args(["-S", "/tmp/fake-antigravity.sock"])
        .env_clear()
        .env("PATH", format!("{}:/usr/bin:/bin", root.display()))
        .env("NODEPROBE_PROVIDERS", fixtures.join("providers.tsv"))
        .env("NODEPROBE_FIXTURES", fixtures.join("titles.tsv"))
        .output()
        .unwrap();
    assert!(
        output.status.success(),
        "stderr={}",
        String::from_utf8_lossy(&output.stderr)
    );
    let report: serde_json::Value = serde_json::from_slice(&output.stdout).unwrap();
    assert!(report.get("error").is_none(), "{report}");
    let nodes = report["nodes"].as_array().unwrap();
    assert_eq!(nodes.len(), 1);
    assert_eq!(nodes[0]["provider"], "antigravity");
    assert_eq!(nodes[0]["activity"], "unknown");
    assert_eq!(nodes[0]["state"], "unknown");
    assert_eq!(nodes[0]["health"], "unknown");
    assert_eq!(nodes[0]["background_tasks"], "unknown");
    fs::remove_dir_all(root).unwrap();
}

#[test]
fn fake_tmux_inventory_is_read_only_and_unknown_is_explicit() {
    let root = std::env::temp_dir().join(format!("nodeprobe-fake-{}", std::process::id()));
    let _ = fs::remove_dir_all(&root);
    fs::create_dir_all(&root).unwrap();
    let script = root.join("tmux");
    fs::write(
        &script,
        r##"#!/bin/sh
if [ "$1" = "-S" ] || [ "$1" = "-L" ]; then shift 2; fi
case "$1" in
  list-panes) printf 'sess\0372\037mystery\037%%7\0370\037zsh\037※ unknown\037/tmp/project\n' ;;
  *) exit 2 ;;
esac
"##,
    )
    .unwrap();
    fs::set_permissions(&script, fs::Permissions::from_mode(0o755)).unwrap();
    let old_path = std::env::var_os("PATH");
    let old_providers = std::env::var_os("NODEPROBE_PROVIDERS");
    let old = std::env::var_os("PATH").unwrap_or_default();
    let path = std::ffi::OsString::from(root.to_string_lossy().to_string() + ":")
        .into_string()
        .unwrap();
    let path = format!("{path}{}", old.to_string_lossy());
    std::env::set_var("PATH", path);
    std::env::set_var("NODEPROBE_PROVIDERS", root.join("missing-providers.tsv"));

    let report = probe(SocketSpec::Path("/tmp/fake.sock".into())).unwrap();
    assert_eq!(report.schema_version, SCHEMA_VERSION);
    assert_eq!(report.nodes.len(), 1);
    let node = &report.nodes[0];
    assert_eq!(node.provider, "unknown");
    assert_eq!(node.state, "unknown");
    assert_eq!(node.evidence.codepoint.as_deref(), Some("U+203B"));
    assert_eq!(node.background_tasks, BackgroundTasks::Unknown);
    let error = report.error.as_ref().expect("corpus capability error");
    assert_eq!(error.kind, "provider_corpus_unavailable");
    assert!(error.message.contains("read"), "{}", error.message);

    match old_path {
        Some(v) => std::env::set_var("PATH", v),
        None => std::env::remove_var("PATH"),
    }
    match old_providers {
        Some(v) => std::env::set_var("NODEPROBE_PROVIDERS", v),
        None => std::env::remove_var("NODEPROBE_PROVIDERS"),
    }
    let _ = fs::remove_dir_all(root);
}
