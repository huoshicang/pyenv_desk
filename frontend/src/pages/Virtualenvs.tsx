import { Fragment, useEffect, useMemo, useRef, useState } from "react";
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
  packagesRev: number;
  onRefresh: () => void;
  onCreate: (req: VenvRequest, activate: boolean) => void;
  onDelete: (path: string) => void;
  onClone: (path: string, target: string) => void;
  onRename: (path: string, newName: string) => void;
  onSwitchBase: (path: string, version: string) => void;
  onImport: () => void;
  onRemove: (path: string) => void;
  onInstallPackages: (path: string, specs: string[]) => void;
  onUninstallPackage: (path: string, name: string) => void;
  onInstallRequirements: (path: string, file: string) => void;
  onExportRequirements: (path: string) => void;
}

function joinPath(dir: string, name: string) {
  const sep = dir.includes("\\") && !dir.includes("/") ? "\\" : "/";
  return dir.replace(/[\\/]+$/, "") + sep + name;
}

function parentDir(p: string) {
  const sep = p.includes("\\") && !p.includes("/") ? "\\" : "/";
  const trimmed = p.replace(/[\\/]+$/, "");
  const idx = trimmed.lastIndexOf(sep);
  if (idx < 0) return trimmed;
  if (idx === 0) return sep;
  return trimmed.slice(0, idx);
}

function baseName(p: string) {
  const sep = p.includes("\\") && !p.includes("/") ? "\\" : "/";
  const trimmed = p.replace(/[\\/]+$/, "");
  const idx = trimmed.lastIndexOf(sep);
  return idx < 0 ? trimmed : trimmed.slice(idx + 1);
}

function minorOf(version: string) {
  const parts = version.trim().replace(/^v/, "").split(".");
  if (parts.length < 2) return "";
  const major = (parts[0].match(/^\d+/) ?? [""])[0];
  const minor = (parts[1].match(/^\d+/) ?? [""])[0];
  return major && minor ? `${major}.${minor}` : "";
}

interface MenuItem {
  label: string;
  danger?: boolean;
  divider?: boolean;
  onClick: () => void;
}

function RowMenu({ items, disabled }: { items: MenuItem[]; disabled?: boolean }) {
  const [open, setOpen] = useState(false);
  const [pos, setPos] = useState<{ top?: number; bottom?: number; right: number } | null>(null);
  const wrapRef = useRef<HTMLDivElement>(null);
  const btnRef = useRef<HTMLButtonElement>(null);

  const close = () => {
    setOpen(false);
    setPos(null);
  };

  useEffect(() => {
    if (!open) return;
    const onDoc = (e: MouseEvent) => {
      if (wrapRef.current && !wrapRef.current.contains(e.target as Node)) close();
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        e.stopPropagation();
        close();
      }
    };
    const onScroll = () => close();
    document.addEventListener("mousedown", onDoc);
    document.addEventListener("keydown", onKey, true);
    window.addEventListener("resize", onScroll);
    window.addEventListener("scroll", onScroll, true);
    return () => {
      document.removeEventListener("mousedown", onDoc);
      document.removeEventListener("keydown", onKey, true);
      window.removeEventListener("resize", onScroll);
      window.removeEventListener("scroll", onScroll, true);
    };
  }, [open]);

  function toggle() {
    if (open) {
      close();
      return;
    }
    const rect = btnRef.current?.getBoundingClientRect();
    if (!rect) return;
    const right = window.innerWidth - rect.right;
    const openUp = window.innerHeight - rect.bottom < 190 && rect.top > 190;
    setPos(
      openUp
        ? { bottom: window.innerHeight - rect.top + 5, right }
        : { top: rect.bottom + 5, right }
    );
    setOpen(true);
  }

  return (
    <div className="row-menu" ref={wrapRef}>
      <button
        ref={btnRef}
        type="button"
        className="btn ghost icon"
        title="更多操作"
        aria-label="更多操作"
        disabled={disabled}
        onClick={toggle}
      >
        <Icon name="more" size={14} />
      </button>
      {open && pos && (
        <div
          className="popover row-menu-pop"
          style={{
            position: "fixed",
            top: pos.top ?? "auto",
            bottom: pos.bottom ?? "auto",
            right: pos.right,
            minWidth: 150,
          }}
        >
          {items.map((item) => (
            <Fragment key={item.label}>
              {item.divider && <div className="pop-sep" />}
              <div
                className={"pop-item" + (item.danger ? " danger" : "")}
                onClick={() => {
                  close();
                  item.onClick();
                }}
              >
                <span>{item.label}</span>
              </div>
            </Fragment>
          ))}
        </div>
      )}
    </div>
  );
}

export function Virtualenvs({
  venvs,
  installed,
  settings,
  busy,
  packagesRev,
  onRefresh,
  onCreate,
  onDelete,
  onClone,
  onRename,
  onSwitchBase,
  onImport,
  onRemove,
  onInstallPackages,
  onUninstallPackage,
  onInstallRequirements,
  onExportRequirements,
}: Props) {
  const [newOpen, setNewOpen] = useState(false);
  const [activating, setActivating] = useState<VenvInfo | null>(null);
  const [deleting, setDeleting] = useState<VenvInfo | null>(null);
  const [managing, setManaging] = useState<VenvInfo | null>(null);
  const [cloning, setCloning] = useState<VenvInfo | null>(null);
  const [renaming, setRenaming] = useState<VenvInfo | null>(null);
  const [switching, setSwitching] = useState<VenvInfo | null>(null);

  const unhealthy = venvs.filter((v) => v.pythonMissing || v.baseMissing || v.brokenLinks > 0);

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

      {unhealthy.length > 0 && (
        <div className="alert" style={{ marginBottom: 16 }}>
          <Icon name="alert" size={16} />
          <div className="alert-body">
            有 {unhealthy.length} 个虚拟环境存在问题：
            {unhealthy
              .slice(0, 3)
              .map((v) => v.name)
              .join("、")}
            {unhealthy.length > 3 ? " 等" : ""}。通常是基础 Python 版本被卸载，或软链继承的源环境已被删除。
            基础版本缺失时，可用对应环境的「切换版本」切换到已安装的同系列 Python。
          </div>
        </div>
      )}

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
                    {v.pythonMissing && <span className="badge warn">解释器缺失</span>}
                    {v.baseMissing && <span className="badge warn">基础版本缺失</span>}
                    {v.brokenLinks > 0 && <span className="badge warn">断链 {v.brokenLinks}</span>}
                  </div>
                  <div className="row-desc mono selectable">{v.path}</div>
                </div>
                <div className="row-actions">
                  <button className="btn ghost sm" onClick={() => setManaging(v)}>
                    <Icon name="box" size={12} />
                    包管理
                  </button>
                  <button className="btn ghost sm" onClick={() => setActivating(v)}>
                    <Icon name="play" size={12} />
                    激活
                  </button>
                  <RowMenu
                    disabled={busy}
                    items={[
                      { label: "克隆", onClick: () => setCloning(v) },
                      { label: "切换版本", onClick: () => setSwitching(v) },
                      { label: "重命名", onClick: () => setRenaming(v) },
                      v.imported
                        ? {
                            label: "从列表移除",
                            danger: true,
                            divider: true,
                            onClick: () => onRemove(v.path),
                          }
                        : {
                            label: "删除环境",
                            danger: true,
                            divider: true,
                            onClick: () => setDeleting(v),
                          },
                    ]}
                  />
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

      {managing && (
        <PackagesModal
          venv={managing}
          busy={busy}
          rev={packagesRev}
          onClose={() => setManaging(null)}
          onInstall={onInstallPackages}
          onUninstall={onUninstallPackage}
          onInstallRequirements={onInstallRequirements}
          onExport={onExportRequirements}
        />
      )}

      {cloning && (
        <CloneModal
          venv={cloning}
          busy={busy}
          onClose={() => setCloning(null)}
          onClone={(path, target) => {
            setCloning(null);
            onClone(path, target);
          }}
        />
      )}

      {renaming && (
        <RenameModal
          venv={renaming}
          busy={busy}
          onClose={() => setRenaming(null)}
          onRename={(path, newName) => {
            setRenaming(null);
            onRename(path, newName);
          }}
        />
      )}

      {switching && (
        <SwitchBaseModal
          venv={switching}
          installed={installed}
          busy={busy}
          onClose={() => setSwitching(null)}
          onSwitch={(path, version) => {
            setSwitching(null);
            onSwitchBase(path, version);
          }}
        />
      )}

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

function SwitchBaseModal({
  venv,
  installed,
  busy,
  onClose,
  onSwitch,
}: {
  venv: VenvInfo;
  installed: PythonVersion[];
  busy: boolean;
  onClose: () => void;
  onSwitch: (path: string, version: string) => void;
}) {
  const currentMinor = minorOf(venv.baseVersion);
  const candidates = useMemo(
    () =>
      currentMinor
        ? installed.filter((v) => v.name !== venv.baseVersion && minorOf(v.name) === currentMinor)
        : [],
    [installed, venv.baseVersion, currentMinor]
  );
  const [target, setTarget] = useState(candidates[0]?.name ?? "");

  useEffect(() => {
    if (!candidates.some((v) => v.name === target)) {
      setTarget(candidates[0]?.name ?? "");
    }
  }, [candidates, target]);

  const valid = !!target && candidates.some((v) => v.name === target) && !busy;

  return (
    <Modal
      title={`切换 ${venv.name} 的基础版本`}
      subtitle="将虚拟环境使用的解释器切换到另一个已安装的 pyenv 版本，已安装的包会保留。"
      onClose={onClose}
      footer={
        <>
          <button className="btn ghost" onClick={onClose}>
            取消
          </button>
          <button
            className="btn primary"
            disabled={!valid}
            onClick={() => onSwitch(venv.path, target)}
          >
            <Icon name="refresh" size={13} />
            切换版本
          </button>
        </>
      }
    >
      <div className="field">
        <label className="field-label">当前基础版本</label>
        <div className="mono muted">
          {venv.baseVersion || "未知"}
          {venv.baseMissing ? "（未安装或路径已失效）" : ""}
        </div>
      </div>

      {candidates.length === 0 ? (
        <div className="field-hint">
          {currentMinor
            ? `没有其他 ${currentMinor}.x 版本的 Python 可切换。请先在「Python 版本」页安装同系列版本，或新建虚拟环境。`
            : "无法识别当前环境的基础 Python 版本，无法切换，请新建虚拟环境。"}
        </div>
      ) : (
        <div className="field">
          <label className="field-label">切换到</label>
          <select
            className="select"
            value={target}
            autoFocus
            onChange={(e) => setTarget(e.target.value)}
          >
            {candidates.map((v) => (
              <option key={v.name} value={v.name}>
                {v.name}
              </option>
            ))}
          </select>
        </div>
      )}

      <span className="field-hint">
        仅支持同一 Python 系列（{currentMinor ? `${currentMinor}.x` : "?"}）之间切换，包无需重装；跨系列版本请新建虚拟环境并重新安装依赖。
      </span>
    </Modal>
  );
}

function CloneModal({
  venv,
  busy,
  onClose,
  onClone,
}: {
  venv: VenvInfo;
  busy: boolean;
  onClose: () => void;
  onClone: (path: string, target: string) => void;
}) {
  const [name, setName] = useState(`${baseName(venv.path)}-copy`);
  const [parent, setParent] = useState(parentDir(venv.path));
  const trimmed = name.trim();
  const nameOk = trimmed !== "" && !/[\\/]/.test(trimmed);
  const target = nameOk && parent ? joinPath(parent, trimmed) : "";
  const valid = nameOk && !!parent && target !== venv.path;

  async function pickDir() {
    const dir = await api.chooseDirectory("选择复制环境的位置");
    if (dir) setParent(dir);
  }

  function submit() {
    if (valid) onClone(venv.path, target);
  }

  return (
    <Modal
      title={`克隆 ${venv.name}`}
      subtitle="复制为独立的新环境，包含当前环境中的全部包。"
      onClose={onClose}
      footer={
        <>
          <button className="btn ghost" onClick={onClose}>
            取消
          </button>
          <button className="btn primary" disabled={busy || !valid} onClick={submit}>
            <Icon name="copy" size={13} />
            克隆
          </button>
        </>
      }
    >
      <div className="grid-2">
        <div className="field">
          <label className="field-label">新环境名称</label>
          <input
            className="input"
            value={name}
            autoFocus
            onChange={(e) => setName(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter") submit();
            }}
          />
          {!nameOk && (
            <span className="field-hint" style={{ color: "var(--red)" }}>
              请使用普通文件夹名。
            </span>
          )}
        </div>
        <div className="field">
          <label className="field-label">父目录</label>
          <div className="inline-field">
            <input className="input mono" value={parent} onChange={(e) => setParent(e.target.value)} />
            <button className="btn ghost icon" type="button" onClick={pickDir} title="选择文件夹">
              <Icon name="folder" size={14} />
            </button>
          </div>
        </div>
      </div>
      <div className="field">
        <label className="field-label">目标路径</label>
        <div className="mono selectable muted">{target || "…"}</div>
        <span className="field-hint">
          会用源环境的解释器创建新环境，并把当前环境的包复制过去，不依赖源环境。
        </span>
      </div>
    </Modal>
  );
}

function RenameModal({
  venv,
  busy,
  onClose,
  onRename,
}: {
  venv: VenvInfo;
  busy: boolean;
  onClose: () => void;
  onRename: (path: string, newName: string) => void;
}) {
  const [name, setName] = useState(baseName(venv.path));
  const parent = parentDir(venv.path);
  const trimmed = name.trim();
  const nameOk = trimmed !== "" && trimmed !== "." && trimmed !== ".." && !/[\\/]/.test(trimmed);
  const dest = nameOk ? joinPath(parent, trimmed) : "";
  const valid = nameOk && dest !== venv.path;

  function submit() {
    if (valid) onRename(venv.path, trimmed);
  }

  return (
    <Modal
      title={`重命名 ${venv.name}`}
      subtitle="在同一目录下移动环境，并更新脚本中的路径。"
      onClose={onClose}
      footer={
        <>
          <button className="btn ghost" onClick={onClose}>
            取消
          </button>
          <button className="btn primary" disabled={busy || !valid} onClick={submit}>
            重命名
          </button>
        </>
      }
    >
      <div className="field">
        <label className="field-label">新名称</label>
        <input
          className="input"
          value={name}
          autoFocus
          onChange={(e) => setName(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter") submit();
          }}
        />
        {!nameOk && (
          <span className="field-hint" style={{ color: "var(--red)" }}>
            请使用普通文件夹名。
          </span>
        )}
      </div>
      <div className="field">
        <label className="field-label">路径变化</label>
        <div className="mono selectable muted">{venv.path}</div>
        <div className="mono selectable muted">→ {dest || "…"}</div>
        <span className="field-hint">
          会更新 activate 等脚本里的旧路径；正在使用该环境的终端需要重新激活。
        </span>
      </div>
    </Modal>
  );
}

function PackagesModal({
  venv,
  busy,
  rev,
  onClose,
  onInstall,
  onUninstall,
  onInstallRequirements,
  onExport,
}: {
  venv: VenvInfo;
  busy: boolean;
  rev: number;
  onClose: () => void;
  onInstall: (path: string, specs: string[]) => void;
  onUninstall: (path: string, name: string) => void;
  onInstallRequirements: (path: string, file: string) => void;
  onExport: (path: string) => void;
}) {
  const [packages, setPackages] = useState<PythonPackage[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadErr, setLoadErr] = useState("");
  const [query, setQuery] = useState("");
  const [spec, setSpec] = useState("");
  const [tick, setTick] = useState(0);
  const [pendingDelete, setPendingDelete] = useState<string | null>(null);

  useEffect(() => {
    let alive = true;
    setLoading(true);
    setLoadErr("");
    api
      .envPackages(venv.path)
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
  }, [venv.path, rev, tick]);

  const filtered = useMemo(() => {
    const needle = query.trim().toLowerCase();
    return needle ? packages.filter((p) => p.name.toLowerCase().includes(needle)) : packages;
  }, [packages, query]);

  function install() {
    const specs = spec.trim().split(/\s+/).filter(Boolean);
    if (specs.length === 0) return;
    onInstall(venv.path, specs);
    setSpec("");
  }

  return (
    <>
      <Modal
        title={`${venv.name} · 包管理`}
        subtitle="查看已安装的包，安装、卸载依赖，或导入/导出 requirements.txt。"
        onClose={onClose}
        wide
        footer={
          <>
            {venv.requirements && (
              <button
                className="btn ghost sm"
                onClick={() => onInstallRequirements(venv.path, venv.requirements)}
                disabled={busy}
                title={venv.requirements}
              >
                <Icon name="folder" size={13} />
                从 requirements.txt 安装
              </button>
            )}
            <button className="btn ghost sm" onClick={() => onExport(venv.path)} disabled={busy}>
              <Icon name="download" size={13} />
              导出 requirements.txt
            </button>
            <span className="grow" />
            <button className="btn ghost" onClick={onClose}>
              关闭
            </button>
          </>
        }
      >
        <div className="field">
          <label className="field-label">安装包</label>
          <div className="inline-field">
            <input
              className="input mono"
              placeholder="requests==2.32.0 或 flask"
              value={spec}
              onChange={(e) => setSpec(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter") install();
              }}
              disabled={busy}
            />
            <button className="btn primary sm" onClick={install} disabled={busy || !spec.trim()}>
              <Icon name="plus" size={13} />
              安装
            </button>
          </div>
          <span className="field-hint">支持版本约束；多个包用空格分隔。使用该环境自带的 pip 安装。</span>
        </div>

        <div className="inline-field">
          <div className="search" style={{ flex: 1 }}>
            <Icon name="search" size={14} />
            <input
              className="input"
              placeholder="搜索已安装的包"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
          </div>
          <button
            className="btn ghost icon"
            title="刷新包列表"
            onClick={() => setTick((t) => t + 1)}
            disabled={loading}
          >
            <Icon name="refresh" size={13} />
          </button>
        </div>

        {loading ? (
          <div className="empty" style={{ padding: 20 }}>
            <div className="spinner" />
            <div className="empty-sub">正在读取已安装的包…</div>
          </div>
        ) : loadErr ? (
          <div className="alert">
            <Icon name="alert" size={16} />
            <div className="alert-body">{loadErr}</div>
          </div>
        ) : packages.length === 0 ? (
          <div className="empty-sub" style={{ padding: "4px 0" }}>
            这个环境里还没有安装任何包。
          </div>
        ) : (
          <>
            <div className="muted" style={{ fontSize: 11.5 }}>
              共 {packages.length} 个包{query.trim() ? `，匹配 ${filtered.length} 个` : ""}
            </div>
            <div className="pkg-list" style={{ maxHeight: 280 }}>
              {filtered.length === 0 && (
                <div className="empty-sub" style={{ padding: 16 }}>
                  没有匹配的包
                </div>
              )}
              {filtered.map((p) => (
                <div className="pkg-row" key={p.name} style={{ cursor: "default" }}>
                  <span className="pkg-name">{p.name}</span>
                  {p.version && <span className="pkg-ver mono muted">{p.version}</span>}
                  <button
                    className="btn danger sm"
                    disabled={busy}
                    onClick={() => setPendingDelete(p.name)}
                    title={`从环境卸载 ${p.name}`}
                  >
                    <Icon name="trash" size={12} />
                    卸载
                  </button>
                </div>
              ))}
            </div>
          </>
        )}
      </Modal>

      {pendingDelete && (
        <Modal
          title={`卸载 ${pendingDelete}？`}
          subtitle={`将从 ${venv.name} 中移除这个包。`}
          onClose={() => setPendingDelete(null)}
          footer={
            <>
              <button className="btn ghost" onClick={() => setPendingDelete(null)}>
                取消
              </button>
              <button
                className="btn danger"
                onClick={() => {
                  onUninstall(venv.path, pendingDelete);
                  setPendingDelete(null);
                }}
              >
                <Icon name="trash" size={14} />
                卸载
              </button>
            </>
          }
        >
          <div className="muted">依赖它的其他包可能无法正常导入。</div>
        </Modal>
      )}
    </>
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
