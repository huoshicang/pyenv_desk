import { useEffect, useMemo, useState } from "react";
import { Icon } from "../components/Icon";
import { Modal } from "../components/Modal";
import {
  api,
  type ActivateInfo,
  type AppSettings,
  type PythonPackage,
  type PythonVersion,
  type VenvInfo,
  type VenvRequest,
} from "../lib/api";

interface Props {
  venvs: VenvInfo[];
  installed: PythonVersion[];
  settings: AppSettings | null;
  busy: boolean;
  onRefresh: () => void;
  onCreate: (req: VenvRequest, activate: boolean) => void;
  onDelete: (path: string) => void;
  onImport: () => void;
  onRemove: (path: string) => void;
}

function joinPath(dir: string, name: string) {
  const sep = dir.includes("\\") && !dir.includes("/") ? "\\" : "/";
  return dir.replace(/[\\/]+$/, "") + sep + name;
}

export function Virtualenvs({
  venvs,
  installed,
  settings,
  busy,
  onRefresh,
  onCreate,
  onDelete,
  onImport,
  onRemove,
}: Props) {
  const [newOpen, setNewOpen] = useState(false);
  const [activating, setActivating] = useState<VenvInfo | null>(null);
  const [deleting, setDeleting] = useState<VenvInfo | null>(null);

  return (
    <>
      <div className="page-head">
        <div>
          <h1 className="page-title">虚拟环境</h1>
          <p className="page-sub">
            基于 pyenv 解释器或已有虚拟环境创建隔离环境，可选择性地以软连接继承其中的包。
          </p>
        </div>
        <div style={{ display: "flex", gap: 8 }}>
          <button className="btn ghost icon" title="刷新" onClick={onRefresh} disabled={busy}>
            <Icon name="refresh" size={14} />
          </button>
          <button className="btn ghost" onClick={onImport} disabled={busy}>
            <Icon name="folder" size={14} />
            打开现有环境
          </button>
          <button
            className="btn primary"
            onClick={() => setNewOpen(true)}
            disabled={busy || (installed.length === 0 && venvs.length === 0)}
          >
            <Icon name="plus" size={14} />
            新建虚拟环境
          </button>
        </div>
      </div>

      <div className="group">
        <div className="group-head">
          <span className="group-title">
            环境<span className="count">{venvs.length}</span>
          </span>
        </div>
        <div className="group-body">
          {venvs.length === 0 ? (
            <div className="empty">
              <div className="empty-icon">
                <Icon name="box" size={18} />
              </div>
              <div className="empty-title">还没有虚拟环境</div>
              <div className="empty-sub">
                {installed.length === 0
                  ? "请先在“Python 版本”页安装一个解释器，再回来创建虚拟环境。"
                  : "选择一个基础解释器（或已有虚拟环境），按需软链继承其中的包。"}
              </div>
              <button
                className="btn primary sm"
                onClick={() => setNewOpen(true)}
                disabled={installed.length === 0 && venvs.length === 0}
                style={{ marginTop: 6 }}
              >
                <Icon name="plus" size={13} />
                新建虚拟环境
              </button>
              <button className="btn ghost sm" onClick={onImport} style={{ marginTop: 6 }}>
                <Icon name="folder" size={13} />
                打开现有环境
              </button>
            </div>
          ) : (
            venvs.map((v) => (
              <div className="row" key={v.path}>
                <div className="row-icon accent">
                  <Icon name="box" size={15} />
                </div>
                <div className="row-main">
                  <div className="row-name">
                    <span className="name-text">{v.name}</span>
                    {v.baseVersion && <span className="badge">{v.baseVersion}</span>}
                    {v.linked > 0 && <span className="badge accent">软链 {v.linked}</span>}
                    {v.systemSite && <span className="badge warn">system-site</span>}
                    {v.imported && <span className="badge muted">导入</span>}
                  </div>
                  <div className="row-desc mono selectable">{v.path}</div>
                </div>
                <div className="row-actions">
                  <button className="btn ghost sm" onClick={() => setActivating(v)}>
                    <Icon name="play" size={12} />
                    激活
                  </button>
                  {v.imported ? (
                    <button
                      className="btn ghost sm"
                      title="从列表移除（不删除磁盘文件）"
                      disabled={busy}
                      onClick={() => onRemove(v.path)}
                    >
                      <Icon name="x" size={12} />
                      移除
                    </button>
                  ) : (
                    <button
                      className="btn danger icon"
                      title="删除"
                      disabled={busy}
                      onClick={() => setDeleting(v)}
                    >
                      <Icon name="trash" size={14} />
                    </button>
                  )}
                </div>
              </div>
            ))
          )}
        </div>
      </div>

      {newOpen && (
        <NewVenvModal
          installed={installed}
          venvs={venvs}
          settings={settings}
          onClose={() => setNewOpen(false)}
          onCreate={(req, activate) => {
            setNewOpen(false);
            onCreate(req, activate);
          }}
        />
      )}

      {activating && <ActivateModal venv={activating} onClose={() => setActivating(null)} />}

      {deleting && (
        <Modal
          title={`删除 ${deleting.name}？`}
          subtitle="环境目录及其中的包将从磁盘删除。"
          onClose={() => setDeleting(null)}
          footer={
            <>
              <button className="btn ghost" onClick={() => setDeleting(null)}>
                取消
              </button>
              <button
                className="btn danger"
                onClick={() => {
                  onDelete(deleting.path);
                  setDeleting(null);
                }}
              >
                <Icon name="trash" size={14} />
                删除
              </button>
            </>
          }
        >
          <div className="mono selectable muted">{deleting.path}</div>
        </Modal>
      )}
    </>
  );
}

function NewVenvModal({
  installed,
  venvs,
  settings,
  onClose,
  onCreate,
}: {
  installed: PythonVersion[];
  venvs: VenvInfo[];
  settings: AppSettings | null;
  onClose: () => void;
  onCreate: (req: VenvRequest, activate: boolean) => void;
}) {
  const [base, setBase] = useState(installed[0]?.name ?? venvs[0]?.path ?? "");
  const [name, setName] = useState("");
  const [parent, setParent] = useState(settings?.venvsDir ?? "");
  const [packages, setPackages] = useState<PythonPackage[]>([]);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [query, setQuery] = useState("");
  const [loading, setLoading] = useState(false);
  const [loadErr, setLoadErr] = useState("");

  useEffect(() => {
    if (!base) {
      setPackages([]);
      setSelected(new Set());
      return;
    }
    let alive = true;
    setLoading(true);
    setLoadErr("");
    setQuery("");
    setSelected(new Set());
    api
      .listPackages(base)
      .then((list) => {
        if (!alive) return;
        setPackages(list);
        setLoading(false);
      })
      .catch((e) => {
        if (!alive) return;
        setPackages([]);
        setLoadErr(String(e));
        setLoading(false);
      });
    return () => {
      alive = false;
    };
  }, [base]);

  const filtered = useMemo(() => {
    const needle = query.trim().toLowerCase();
    const list = needle ? packages.filter((p) => p.name.toLowerCase().includes(needle)) : packages;
    return list.slice(0, 400);
  }, [packages, query]);

  const target = useMemo(() => {
    if (!parent || !name.trim()) return "";
    return joinPath(parent, name.trim());
  }, [parent, name]);

  const valid = !!base && !!name.trim() && !!parent;
  const nameOk = !name.includes("/") && !name.includes("\\");

  function toggle(pkg: string) {
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(pkg)) next.delete(pkg);
      else next.add(pkg);
      return next;
    });
  }

  function selectAllVisible() {
    setSelected((prev) => {
      const next = new Set(prev);
      filtered.forEach((p) => next.add(p.name));
      return next;
    });
  }

  function submit(activate: boolean) {
    onCreate({ baseVersion: base, target, packages: Array.from(selected) }, activate);
  }

  async function pickDir() {
    const dir = await api.chooseDirectory("选择虚拟环境的创建位置");
    if (dir) setParent(dir);
  }

  return (
    <Modal
      title="新建虚拟环境"
      subtitle="选择基础环境，并勾选要软连接继承的包。"
      onClose={onClose}
      footer={
        <>
          <button className="btn ghost" onClick={onClose}>
            取消
          </button>
          <button className="btn" disabled={!valid || !nameOk} onClick={() => submit(false)}>
            创建
          </button>
          <button
            className="btn primary"
            disabled={!valid || !nameOk}
            onClick={() => submit(true)}
          >
            <Icon name="play" size={13} />
            创建并激活
          </button>
        </>
      }
    >
      <div className="grid-2">
        <div className="field">
          <label className="field-label">基础环境</label>
          <select className="select" value={base} onChange={(e) => setBase(e.target.value)}>
            {installed.length > 0 && (
              <optgroup label="pyenv 解释器">
                {installed.map((v) => (
                  <option key={v.name} value={v.name}>
                    {v.name}
                  </option>
                ))}
              </optgroup>
            )}
            {venvs.length > 0 && (
              <optgroup label="现有虚拟环境">
                {venvs.map((v) => (
                  <option key={v.path} value={v.path}>
                    {v.name}
                    {v.baseVersion ? ` · ${v.baseVersion}` : ""}
                  </option>
                ))}
              </optgroup>
            )}
          </select>
        </div>
        <div className="field">
          <label className="field-label">名称</label>
          <input
            className="input"
            placeholder="my-project"
            value={name}
            autoFocus
            onChange={(e) => setName(e.target.value)}
          />
          {!nameOk && (
            <span className="field-hint" style={{ color: "var(--red)" }}>
              请使用普通文件夹名。
            </span>
          )}
        </div>
      </div>

      <div className="field">
        <label className="field-label">父目录</label>
        <div className="inline-field">
          <input className="input mono" value={parent} onChange={(e) => setParent(e.target.value)} />
          <button className="btn ghost icon" type="button" onClick={pickDir} title="选择文件夹">
            <Icon name="folder" size={14} />
          </button>
        </div>
        {target && <span className="field-hint mono selectable">将创建 {target}</span>}
      </div>

      <div className="field">
        <div className="pkg-head">
          <label className="field-label">继承的包（软连接）</label>
          <div style={{ display: "flex", gap: 6 }}>
            <button
              className="btn ghost sm"
              type="button"
              onClick={selectAllVisible}
              disabled={filtered.length === 0}
            >
              全选
            </button>
            <button
              className="btn ghost sm"
              type="button"
              onClick={() => setSelected(new Set())}
              disabled={selected.size === 0}
            >
              清空
            </button>
          </div>
        </div>
        <span className="field-hint">
          从上面的基础环境按软连接引入选中的包；全不选则不继承任何包。
        </span>
      </div>

      {loading ? (
        <div className="empty" style={{ padding: 20 }}>
          <div className="spinner" />
          <div className="empty-sub">正在读取基础环境中的包…</div>
        </div>
      ) : loadErr ? (
        <div className="alert">
          <Icon name="alert" size={16} />
          <div className="alert-body">{loadErr}</div>
        </div>
      ) : packages.length === 0 ? (
        <div className="empty-sub" style={{ padding: "4px 0" }}>
          这个基础环境里没有可继承的包。
        </div>
      ) : (
        <>
          <div className="search">
            <Icon name="search" size={14} />
            <input
              className="input"
              placeholder="搜索包名"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
          </div>
          <div className="muted" style={{ fontSize: 11.5 }}>
            已选 {selected.size} / {packages.length} 个包
          </div>
          <div className="pkg-list">
            {filtered.length === 0 && (
              <div className="empty-sub" style={{ padding: 16 }}>
                没有匹配的包
              </div>
            )}
            {filtered.map((p) => {
              const on = selected.has(p.name);
              return (
                <button
                  key={p.name}
                  type="button"
                  className={"pkg-row" + (on ? " on" : "")}
                  onClick={() => toggle(p.name)}
                >
                  <span className={"checkbox" + (on ? " on" : "")}>
                    {on && <Icon name="check" size={11} strokeWidth={2.5} />}
                  </span>
                  <span className="pkg-name">{p.name}</span>
                  {p.version && <span className="pkg-ver mono muted">{p.version}</span>}
                </button>
              );
            })}
          </div>
        </>
      )}
    </Modal>
  );
}

function ActivateModal({ venv, onClose }: { venv: VenvInfo; onClose: () => void }) {
  const [info, setInfo] = useState<ActivateInfo | null>(null);
  const [error, setError] = useState("");
  const [copied, setCopied] = useState(false);
  const [terminals, setTerminals] = useState(true);

  useEffect(() => {
    api
      .activateInfo(venv.path)
      .then(setInfo)
      .catch((e) => setError(String(e)));
  }, [venv.path]);

  async function copy() {
    if (!info) return;
    await api.copyText(info.command);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  }

  async function openTerminal() {
    try {
      await api.openTerminal(venv.path);
    } catch (e) {
      setTerminals(false);
      setError(String(e));
    }
  }

  return (
    <Modal
      title={`激活 ${venv.name}`}
      subtitle="GUI 无法修改你的 shell 环境，请复制命令或用终端打开。"
      onClose={onClose}
      footer={
        <>
          <button className="btn ghost" onClick={onClose}>
            关闭
          </button>
          <button className="btn" onClick={copy}>
            <Icon name={copied ? "check" : "copy"} size={14} />
            {copied ? "已复制" : "复制命令"}
          </button>
          <button className="btn primary" onClick={openTerminal}>
            <Icon name="terminal" size={14} />
            在终端中打开
          </button>
        </>
      }
    >
      {error && (
        <div className="alert">
          <Icon name="alert" size={16} />
          <div className="alert-body">{error}</div>
        </div>
      )}
      <div className="field">
        <label className="field-label">Shell 命令</label>
        <div className="log" style={{ maxHeight: "none" }}>
          <div className="line selectable">{info ? info.command : "…"}</div>
        </div>
      </div>
      <div className="field">
        <label className="field-label">解释器</label>
        <div className="mono selectable muted">{info?.venvPython ?? venv.path}</div>
      </div>
      {!terminals && (
        <div className="field-hint">
          系统上未找到可用的终端启动器——请把命令复制到你的 shell 中执行。
        </div>
      )}
    </Modal>
  );
}
