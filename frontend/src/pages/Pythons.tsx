import { useEffect, useMemo, useState } from "react";
import { Icon } from "../components/Icon";
import { Modal } from "../components/Modal";
import { PillSelect } from "../components/PillSelect";
import { api, type PythonVersion, type StatusInfo } from "../lib/api";

interface Props {
  status: StatusInfo | null;
  installed: PythonVersion[];
  busy: boolean;
  onRefresh: () => void;
  onInstall: (version: string) => void;
  onUninstall: (version: string) => void;
  onSetGlobal: (version: string) => void;
  onSetLocal: (dir: string, version: string) => Promise<void>;
  onInstallPyenv: () => void;
}

export function Pythons({
  status,
  installed,
  busy,
  onRefresh,
  onInstall,
  onUninstall,
  onSetGlobal,
  onSetLocal,
  onInstallPyenv,
}: Props) {
  const [installOpen, setInstallOpen] = useState(false);
  const [installQuery, setInstallQuery] = useState("");
  const [pendingDelete, setPendingDelete] = useState<PythonVersion | null>(null);

  const found = !!status?.pyenvFound;
  const globalVersion = status?.globalVersion ?? "";
  const globalOptions = installed.map((v) => ({ value: v.name, label: v.name }));
  const globalBroken =
    !!globalVersion &&
    globalVersion !== "system" &&
    !installed.some((v) => v.name === globalVersion);

  async function chooseLocal(v: PythonVersion) {
    const dir = await api.chooseDirectory(`为项目文件夹设置 ${v.name} 的本地版本`);
    if (dir) onSetLocal(dir, v.name);
  }

  return (
    <>
      <div className="page-head">
        <div>
          <h1 className="page-title">Python 版本</h1>
          <p className="page-sub">
            用 pyenv 安装解释器、切换全局版本，或删除不再使用的版本。
          </p>
        </div>
        <div style={{ display: "flex", gap: 8 }}>
          <button className="btn ghost icon" title="刷新" onClick={onRefresh} disabled={busy}>
            <Icon name="refresh" size={14} />
          </button>
          <button
            className="btn primary"
            onClick={() => {
              setInstallQuery("");
              setInstallOpen(true);
            }}
            disabled={!found || busy}
          >
            <Icon name="plus" size={14} />
            安装版本
          </button>
        </div>
      </div>

      {!found && (
        <div className="alert" style={{ marginBottom: 16 }}>
          <Icon name="alert" size={16} />
          <div className="alert-body">
            <strong>未检测到 pyenv。</strong> {status?.error || "请先安装 pyenv，然后重新打开应用。"}
            <div className="muted" style={{ marginTop: 4 }}>
              常见位置：<code>/opt/homebrew/bin/pyenv</code>（Homebrew）或{" "}
              <code>~/.pyenv/bin/pyenv</code>（git 安装）。可在“设置”中指定根目录。
            </div>
            <button
              className="btn primary sm"
              style={{ marginTop: 10 }}
              onClick={onInstallPyenv}
              disabled={busy}
            >
              <Icon name="download" size={13} />
              安装 pyenv
            </button>
          </div>
        </div>
      )}

      {globalBroken && (
        <div className="alert" style={{ marginBottom: 16 }}>
          <Icon name="alert" size={16} />
          <div className="alert-body">
            <strong>全局版本 {globalVersion} 已不存在。</strong> pyenv 会持续报错，shim 也无法正常工作。
            请重新安装该版本，或在下方的「已安装」中切换全局版本。
            <button
              className="btn primary sm"
              style={{ marginTop: 10 }}
              onClick={() => {
                setInstallQuery(globalVersion);
                setInstallOpen(true);
              }}
              disabled={busy || !found}
            >
              <Icon name="download" size={13} />
              重新安装 {globalVersion}
            </button>
          </div>
        </div>
      )}

      <div className="group">
        <div className="group-head">
          <span className="group-title">
            已安装<span className="count">{installed.length}</span>
          </span>
          <PillSelect
            value={globalVersion}
            options={globalOptions}
            onChange={onSetGlobal}
            placeholder="全局版本"
            disabled={busy || installed.length === 0}
            minWidth={170}
            up
            title="切换全局 Python 版本"
          />
        </div>
        <div className="group-body">
          {installed.length === 0 ? (
            <div className="empty">
              <div className="empty-icon">
                <Icon name="code" size={18} />
              </div>
              <div className="empty-title">尚未安装任何解释器</div>
              <div className="empty-sub">
                安装一个 Python 版本即可开始。pyenv 会从源码下载并编译，首次安装可能较久。
              </div>
              <button
                className="btn primary sm"
                onClick={() => {
                  setInstallQuery("");
                  setInstallOpen(true);
                }}
                disabled={!found}
                style={{ marginTop: 6 }}
              >
                <Icon name="plus" size={13} />
                安装版本
              </button>
            </div>
          ) : (
            installed.map((v) => (
              <div className="row" key={v.name}>
                <div className="row-icon accent">
                  <Icon name="code" size={15} />
                </div>
                <div className="row-main">
                  <div className="row-name">
                    <span className="name-text mono" style={{ fontSize: 12.5 }}>
                      {v.name}
                    </span>
                    {v.global && <span className="badge accent">全局</span>}
                  </div>
                  <div className="row-desc mono selectable">{v.path}</div>
                </div>
                <div className="row-actions">
                  <button
                    className="btn ghost sm"
                    onClick={() => chooseLocal(v)}
                    disabled={busy}
                    title="将 .python-version 写入某个文件夹"
                  >
                    设为本地…
                  </button>
                  {!v.global && (
                    <button className="btn ghost sm" onClick={() => onSetGlobal(v.name)} disabled={busy}>
                      设为全局
                    </button>
                  )}
                  <button
                    className="btn danger icon"
                    title={v.global ? "请先切换全局版本再卸载" : "卸载"}
                    disabled={busy || v.global}
                    onClick={() => setPendingDelete(v)}
                  >
                    <Icon name="trash" size={14} />
                  </button>
                </div>
              </div>
            ))
          )}
        </div>
      </div>

      {installOpen && (
        <InstallModal
          initialQuery={installQuery}
          onClose={() => setInstallOpen(false)}
          onInstall={(v) => {
            setInstallOpen(false);
            onInstall(v);
          }}
        />
      )}

      {pendingDelete && (
        <Modal
          title={`卸载 Python ${pendingDelete.name}？`}
          subtitle="这会从 pyenv 中删除该解释器，正在使用它的环境将失去对应的 Python。"
          onClose={() => setPendingDelete(null)}
          footer={
            <>
              <button className="btn ghost" onClick={() => setPendingDelete(null)}>
                取消
              </button>
              <button
                className="btn danger"
                onClick={() => {
                  onUninstall(pendingDelete.name);
                  setPendingDelete(null);
                }}
              >
                <Icon name="trash" size={14} />
                卸载
              </button>
            </>
          }
        >
          <div className="mono selectable muted">{pendingDelete.path}</div>
        </Modal>
      )}
    </>
  );
}

function InstallModal({
  initialQuery = "",
  onClose,
  onInstall,
}: {
  initialQuery?: string;
  onClose: () => void;
  onInstall: (version: string) => void;
}) {
  const [versions, setVersions] = useState<string[]>([]);
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState("");
  const [query, setQuery] = useState(initialQuery);

  useEffect(() => {
    let alive = true;
    api
      .available()
      .then((list) => {
        if (!alive) return;
        setVersions(list);
        setLoaded(true);
      })
      .catch((err) => {
        if (!alive) return;
        setError(String(err));
        setLoaded(true);
      });
    return () => {
      alive = false;
    };
  }, []);

  const filtered = useMemo(() => {
    const needle = query.trim().toLowerCase();
    const base = needle ? versions.filter((v) => v.toLowerCase().includes(needle)) : versions;
    return base.slice(0, 300);
  }, [versions, query]);

  return (
    <Modal
      title="安装 Python 版本"
      subtitle="以下版本可供 pyenv 安装，首次构建会从源码编译。"
      onClose={onClose}
      wide
      footer={
        <button className="btn ghost" onClick={onClose}>
          关闭
        </button>
      }
    >
      <div className="search">
        <Icon name="search" size={14} />
        <input
          className="input"
          placeholder="搜索版本，例如 3.12"
          value={query}
          autoFocus
          onChange={(e) => setQuery(e.target.value)}
        />
      </div>

      {!loaded ? (
        <div className="empty">
          <div className="spinner" />
          <div className="empty-sub">正在读取可用版本…</div>
        </div>
      ) : error ? (
        <div className="alert">
          <Icon name="alert" size={16} />
          <div className="alert-body">{error}</div>
        </div>
      ) : (
        <>
          <div className="muted" style={{ fontSize: 11.5 }}>
            显示 {filtered.length} / {versions.length} 个版本
          </div>
          <div className="group" style={{ margin: 0 }}>
            <div className="group-body" style={{ maxHeight: 320, overflowY: "auto" }}>
              {filtered.length === 0 && (
                <div className="empty-sub" style={{ padding: 16 }}>
                  没有匹配的版本
                </div>
              )}
              {filtered.map((v) => (
                <div
                  className="row"
                  key={v}
                  style={{ minHeight: 40, cursor: "default" }}
                  onClick={() => onInstall(v)}
                >
                  <div className="row-icon">
                    <Icon name="download" size={14} />
                  </div>
                  <div className="row-main">
                    <div className="row-name">
                      <span className="name-text mono" style={{ fontSize: 12.5 }}>
                        {v}
                      </span>
                    </div>
                  </div>
                  <span className="badge accent">安装</span>
                </div>
              ))}
            </div>
          </div>
        </>
      )}
    </Modal>
  );
}
