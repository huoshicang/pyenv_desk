import { useEffect, useState } from "react";
import { Icon } from "../components/Icon";
import {
  api,
  type AppSettings,
  type ShellInitInfo,
  type StatusInfo,
} from "../lib/api";

interface Props {
  settings: AppSettings;
  status: StatusInfo | null;
  onSave: (settings: AppSettings) => void;
  notify: (text: string, kind: "ok" | "err" | "info") => void;
}

const THEME_LABEL: Record<string, string> = {
  system: "跟随系统",
  light: "浅色",
  dark: "深色",
};

export function Settings({ settings, status, onSave, notify }: Props) {
  const [root, setRoot] = useState(settings.pyenvRoot);
  const [venvsDir, setVenvsDir] = useState(settings.venvsDir);
  const [shell, setShell] = useState<ShellInitInfo | null>(null);
  const [applied, setApplied] = useState(false);

  useEffect(() => {
    setRoot(settings.pyenvRoot);
    setVenvsDir(settings.venvsDir);
  }, [settings.pyenvRoot, settings.venvsDir]);

  useEffect(() => {
    api
      .shellInit()
      .then(setShell)
      .catch(() => undefined);
  }, []);

  function save() {
    onSave({ ...settings, pyenvRoot: root, venvsDir });
  }

  function setTheme(theme: string) {
    onSave({ ...settings, pyenvRoot: root, venvsDir, theme });
  }

  async function pickRoot() {
    const dir = await api.chooseDirectory("选择 pyenv 根目录");
    if (dir) setRoot(dir);
  }

  async function pickVenvs() {
    const dir = await api.chooseDirectory("选择虚拟环境的存放目录");
    if (dir) setVenvsDir(dir);
  }

  async function applyShell() {
    try {
      const rc = await api.applyShellInit();
      setApplied(true);
      notify(`Shell 集成已写入 ${rc}`, "ok");
    } catch (e) {
      notify(String(e), "err");
    }
  }

  return (
    <>
      <div className="page-head">
        <div>
          <h1 className="page-title">设置</h1>
          <p className="page-sub">路径、默认值、外观与 shell 集成。</p>
        </div>
        <button className="btn primary" onClick={save}>
          <Icon name="check" size={14} />
          保存
        </button>
      </div>

      <div className="stack">
        {!status?.pyenvFound && (
          <div className="alert">
            <Icon name="alert" size={16} />
            <div className="alert-body">{status?.error || "未检测到 pyenv。"}</div>
          </div>
        )}

        <div className="group">
          <div className="group-head">
            <span className="group-title">环境</span>
          </div>
          <div style={{ padding: 14, display: "flex", flexDirection: "column", gap: 16 }}>
            <div className="field">
              <label className="field-label">pyenv 根目录</label>
              <div className="inline-field">
                <input className="input mono" value={root} onChange={(e) => setRoot(e.target.value)} />
                <button className="btn ghost icon" type="button" onClick={pickRoot} title="选择文件夹">
                  <Icon name="folder" size={14} />
                </button>
              </div>
              <span className="field-hint">
                可执行文件：<span className="mono selectable">{status?.pyenvBin || "未检测到"}</span>
              </span>
            </div>
            <div className="field">
              <label className="field-label">虚拟环境目录</label>
              <div className="inline-field">
                <input
                  className="input mono"
                  value={venvsDir}
                  onChange={(e) => setVenvsDir(e.target.value)}
                />
                <button className="btn ghost icon" type="button" onClick={pickVenvs} title="选择文件夹">
                  <Icon name="folder" size={14} />
                </button>
              </div>
              <span className="field-hint">新建虚拟环境的默认位置。</span>
            </div>
          </div>
        </div>

        <div className="group">
          <div className="group-head">
            <span className="group-title">已检测</span>
          </div>
          <div className="group-body">
            <div className="row">
              <div className="row-icon">
                <Icon name="terminal" size={14} />
              </div>
              <div className="row-main">
                <div className="row-name">pyenv 版本</div>
              </div>
              <span className="mono muted">{status?.pyenvVersion || "—"}</span>
            </div>
            <div className="row">
              <div className="row-icon">
                <Icon name="code" size={14} />
              </div>
              <div className="row-main">
                <div className="row-name">全局解释器</div>
              </div>
              <span className="mono muted">{status?.globalVersion || "—"}</span>
            </div>
            <div className="row">
              <div className="row-icon">
                <Icon name="info" size={14} />
              </div>
              <div className="row-main">
                <div className="row-name">平台</div>
              </div>
              <span className="mono muted">{status?.platform || "—"}</span>
            </div>
          </div>
        </div>

        <div className="group">
          <div className="group-head">
            <span className="group-title">外观</span>
          </div>
          <div className="row">
            <div className="row-icon">
              <Icon name="settings" size={14} />
            </div>
            <div className="row-main">
              <div className="row-name">主题</div>
              <div className="row-desc">跟随系统，或强制浅色 / 深色。</div>
            </div>
            <div className="seg">
              {(["system", "light", "dark"] as const).map((t) => (
                <button
                  key={t}
                  className={settings.theme === t ? "active" : ""}
                  onClick={() => setTheme(t)}
                >
                  {THEME_LABEL[t]}
                </button>
              ))}
            </div>
          </div>
        </div>

        <div className="group">
          <div className="group-head">
            <span className="group-title">Shell 集成</span>
            <button className="btn ghost sm" onClick={applyShell} disabled={!shell}>
              <Icon name="download" size={13} />
              {applied ? "已应用" : "添加到 rc"}
            </button>
          </div>
          <div style={{ padding: 14, display: "flex", flexDirection: "column", gap: 10 }}>
            <div className="field">
              <label className="field-label">目标文件</label>
              <div className="mono selectable muted">{shell?.rcPath || "—"}</div>
            </div>
            <div className="field">
              <label className="field-label">添加的内容（仅一次）</label>
              <div className="log" style={{ maxHeight: 160 }}>
                <pre style={{ margin: 0, font: "inherit", whiteSpace: "pre-wrap" }}>
                  {shell?.snippet || "…"}
                </pre>
              </div>
            </div>
            <span className="field-hint">
              在新 shell 中启用 <span className="mono">pyenv init</span>。已有内容会保留，本段只添加一次。
            </span>
          </div>
        </div>
      </div>
    </>
  );
}
