import { useEffect, useState } from "react";
import { Icon } from "../components/Icon";
import { Modal } from "../components/Modal";
import { Notes } from "../components/Notes";
import {
  api,
  type AppSettings,
  type PyenvManageInfo,
  type ShellInitInfo,
  type StatusInfo,
  type UpdateInfo,
} from "../lib/api";

interface Props {
  settings: AppSettings;
  status: StatusInfo | null;
  busy: boolean;
  onSave: (settings: AppSettings) => void;
  notify: (text: string, kind: "ok" | "err" | "info") => void;
  onUpdatePyenv: () => void;
  onUninstallPyenv: () => void;
  onDownload: (url: string) => void;
  onAutoUpdate: (url: string) => void;
}

const THEME_LABEL: Record<string, string> = {
  system: "跟随系统",
  light: "浅色",
  dark: "深色",
};

function releaseAsset(platform?: string, arch?: string, version?: string) {
  if (!platform || !arch || !version) return null;
  let name = "";
  if (platform === "darwin") {
    if (arch === "arm64") name = "pyenv-desk-macos-arm64.dmg";
    else if (arch === "amd64") name = "pyenv-desk-macos-amd64.dmg";
  } else if (platform === "windows") {
    name = "pyenv-desk-windows-amd64.zip";
  }
  if (!name) return null;
  return {
    name,
    url: `https://github.com/huoshicang/pyenv_desk/releases/download/v${version}/${name}`,
  };
}

export function Settings({
  settings,
  status,
  busy,
  onSave,
  notify,
  onUpdatePyenv,
  onUninstallPyenv,
  onDownload,
  onAutoUpdate,
}: Props) {
  const [root, setRoot] = useState(settings.pyenvRoot);
  const [venvsDir, setVenvsDir] = useState(settings.venvsDir);
  const [updateFeed, setUpdateFeed] = useState(settings.updateFeed);
  const [pipIndex, setPipIndex] = useState(settings.pipIndexUrl);
  const [pythonMirror, setPythonMirror] = useState(settings.pythonBuildMirror);
  const [shell, setShell] = useState<ShellInitInfo | null>(null);
  const [confirmRemoveShell, setConfirmRemoveShell] = useState(false);
  const [version, setVersion] = useState("");
  const [checking, setChecking] = useState(false);
  const [updateInfo, setUpdateInfo] = useState<UpdateInfo | null>(null);
  const [updateErr, setUpdateErr] = useState("");
  const [manage, setManage] = useState<PyenvManageInfo | null>(null);
  const [confirmUninstall, setConfirmUninstall] = useState(false);
  const [notesOpen, setNotesOpen] = useState(false);
  const [confirmUpdate, setConfirmUpdate] = useState(false);

  useEffect(() => {
    api
      .pyenvManageInfo()
      .then(setManage)
      .catch(() => undefined);
  }, [status?.pyenvFound]);

  useEffect(() => {
    setRoot(settings.pyenvRoot);
    setVenvsDir(settings.venvsDir);
    setUpdateFeed(settings.updateFeed);
    setPipIndex(settings.pipIndexUrl);
    setPythonMirror(settings.pythonBuildMirror);
  }, [
    settings.pyenvRoot,
    settings.venvsDir,
    settings.updateFeed,
    settings.pipIndexUrl,
    settings.pythonBuildMirror,
  ]);

  useEffect(() => {
    api
      .appVersion()
      .then(setVersion)
      .catch(() => undefined);
  }, []);

  useEffect(() => {
    api
      .shellInit()
      .then(setShell)
      .catch(() => undefined);
  }, [status?.pyenvRoot, status?.pyenvBin]);

  const asset =
    updateInfo && updateInfo.hasUpdate
      ? releaseAsset(status?.platform, status?.arch, updateInfo.latest)
      : null;

  function save() {
    onSave({
      ...settings,
      pyenvRoot: root,
      venvsDir,
      updateFeed,
      pipIndexUrl: pipIndex,
      pythonBuildMirror: pythonMirror,
    });
  }

  function setTheme(theme: string) {
    onSave({
      ...settings,
      pyenvRoot: root,
      venvsDir,
      updateFeed,
      pipIndexUrl: pipIndex,
      pythonBuildMirror: pythonMirror,
      theme,
    });
  }

  async function checkUpdates() {
    setChecking(true);
    setUpdateErr("");
    setUpdateInfo(null);
    try {
      setUpdateInfo(await api.checkForUpdate(updateFeed));
    } catch (e) {
      setUpdateErr(String(e));
    } finally {
      setChecking(false);
    }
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
      setShell(await api.shellInit());
      notify(`Shell 集成已写入 ${rc}`, "ok");
    } catch (e) {
      notify(String(e), "err");
    }
  }

  async function removeShell() {
    try {
      const rc = await api.removeShellInit();
      setShell(await api.shellInit());
      notify(`已从 ${rc} 移除 Shell 集成`, "ok");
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
        <div className="alert">
          <Icon name="alert" size={16} />
          <div className="alert-body">
            <strong>务必取消勾选 ~/.pyenv。</strong>
            <div style={{ marginTop: 4 }}>
              使用 App Cleaner 等工具更新或卸载本应用时，如果勾选了{" "}
              <span className="mono">~/.pyenv</span>，会连同已安装的 Python 版本一起删除。
              建议直接使用应用内的一键更新；清理工具里请手动取消勾选该目录。
            </div>
          </div>
        </div>

        {!status?.pyenvFound && (
          <div className="alert">
            <Icon name="alert" size={16} />
            <div className="alert-body">
              {status?.error || "未检测到 pyenv。"} 可在「Python 版本」页一键安装。
            </div>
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
            <span className="group-title">镜像与加速</span>
          </div>
          <div style={{ padding: 14, display: "flex", flexDirection: "column", gap: 16 }}>
            <div className="field">
              <div className="pkg-head">
                <label className="field-label">pip 镜像（--index-url）</label>
                <button
                  className="btn ghost sm"
                  type="button"
                  onClick={() => setPipIndex("https://pypi.tuna.tsinghua.edu.cn/simple")}
                >
                  填入清华源
                </button>
              </div>
              <input
                className="input mono"
                value={pipIndex}
                placeholder="https://pypi.tuna.tsinghua.edu.cn/simple"
                onChange={(e) => setPipIndex(e.target.value)}
              />
              <span className="field-hint">安装依赖时传给该环境的 pip；留空则使用默认 PyPI。</span>
            </div>
            <div className="field">
              <div className="pkg-head">
                <label className="field-label">Python 源码镜像（PYTHON_BUILD_MIRROR_URL）</label>
                <button
                  className="btn ghost sm"
                  type="button"
                  onClick={() => setPythonMirror("https://mirrors.huaweicloud.com/python")}
                >
                  填入华为云
                </button>
              </div>
              <input
                className="input mono"
                value={pythonMirror}
                placeholder="https://mirrors.huaweicloud.com/python"
                onChange={(e) => setPythonMirror(e.target.value)}
              />
              <span className="field-hint">
                安装 Python 版本时替换 python.org 下载源，加速源码包下载；留空则使用官方源。
              </span>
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

        {status?.pyenvFound && (
          <div className="group">
            <div className="group-head">
              <span className="group-title">pyenv 管理</span>
              <span className="badge muted">
                {manage?.kind === "brew" ? "Homebrew" : "git 仓库"}
              </span>
            </div>
            <div style={{ padding: 14, display: "flex", flexDirection: "column", gap: 12 }}>
              <div className="field">
                <label className="field-label">安装位置</label>
                <div className="mono selectable muted">{manage?.root || status?.pyenvRoot || "—"}</div>
              </div>
              <div style={{ display: "flex", gap: 8 }}>
                <button className="btn ghost sm" onClick={onUpdatePyenv} disabled={busy}>
                  <Icon name="refresh" size={13} />
                  更新 pyenv
                </button>
                <button
                  className="btn danger sm"
                  onClick={() => setConfirmUninstall(true)}
                  disabled={busy}
                >
                  <Icon name="trash" size={13} />
                  卸载 pyenv
                </button>
              </div>
            </div>
          </div>
        )}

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
            <div style={{ display: "flex", gap: 6 }}>
              <button
                className="btn ghost sm"
                onClick={applyShell}
                disabled={!shell || !!shell?.applied}
              >
                <Icon name="download" size={13} />
                {shell?.applied ? "已写入" : "添加到 rc"}
              </button>
              {shell?.applied && (
                <button className="btn danger sm" onClick={() => setConfirmRemoveShell(true)}>
                  <Icon name="trash" size={13} />
                  撤销写入
                </button>
              )}
            </div>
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

        <div className="group">
          <div className="group-head">
            <span className="group-title">关于与更新</span>
            <button className="btn ghost sm" onClick={checkUpdates} disabled={checking}>
              {checking ? <span className="spinner" /> : <Icon name="refresh" size={13} />}
              检查更新
            </button>
          </div>
          <div style={{ padding: 14, display: "flex", flexDirection: "column", gap: 14 }}>
            <div className="row" style={{ minHeight: 0, padding: 0 }}>
              <div className="row-main">
                <div className="row-name">当前版本</div>
              </div>
              <span className="mono muted">{version || "…"}</span>
            </div>
            <div className="field">
              <label className="field-label">更新源</label>
              <input
                className="input mono"
                value={updateFeed}
                placeholder="https://pyenv.tututu.icu/version.json"
                onChange={(e) => setUpdateFeed(e.target.value)}
              />
              <span className="field-hint">
                支持 GitHub Releases 接口或自定义 JSON（version / url / notes）。留空则不检查。
              </span>
            </div>
            {updateErr && (
              <div className="alert">
                <Icon name="alert" size={16} />
                <div className="alert-body">{updateErr}</div>
              </div>
            )}
            {updateInfo && (
              <div>
                {!updateInfo.configured ? (
                  <span className="muted">未配置更新源。</span>
                ) : updateInfo.hasUpdate ? (
                  <div className="update-row">
                    <div className="row-main">
                      <div className="row-name">发现新版本 {updateInfo.latest}</div>
                      <div className="row-desc">当前版本 {updateInfo.current}</div>
                    </div>
                    <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
                      {updateInfo.notes && (
                        <button className="btn ghost sm" onClick={() => setNotesOpen(true)}>
                          查看详情
                        </button>
                      )}
                      {asset && (
                        <button className="btn ghost sm" onClick={() => onDownload(asset.url)}>
                          仅下载
                        </button>
                      )}
                      {asset && (
                        <button className="btn primary sm" onClick={() => setConfirmUpdate(true)}>
                          <Icon name="download" size={13} />
                          下载并安装
                        </button>
                      )}
                    </div>
                  </div>
                ) : (
                  <span className="muted">已是最新版本（{updateInfo.current}）。</span>
                )}
              </div>
            )}
          </div>
        </div>
      </div>

      {confirmUninstall && (
        <Modal
          title="卸载 pyenv？"
          subtitle="这会移除 pyenv 本身。"
          onClose={() => setConfirmUninstall(false)}
          footer={
            <>
              <button className="btn ghost" onClick={() => setConfirmUninstall(false)}>
                取消
              </button>
              <button
                className="btn danger"
                onClick={() => {
                  setConfirmUninstall(false);
                  onUninstallPyenv();
                }}
              >
                <Icon name="trash" size={14} />
                卸载
              </button>
            </>
          }
        >
          {manage?.kind === "git" ? (
            <div className="alert">
              <Icon name="alert" size={16} />
              <div className="alert-body">
                将移除 git 安装的 pyenv。如果 <span className="mono">{manage.root}/versions</span>{" "}
                里还有 Python 版本，会拒绝卸载以避免误删；需要先备份并手动处理。
              </div>
            </div>
          ) : (
            <div className="muted selectable">
              将卸载 Homebrew 中的 pyenv。已安装的 Python 版本会保留在{" "}
              <span className="mono">{manage?.root || status?.pyenvRoot}/versions</span>。
            </div>
          )}
        </Modal>
      )}

      {confirmUpdate && asset && updateInfo && (
        <Modal
          title={`更新到 ${updateInfo.latest}？`}
          subtitle="将下载并替换当前应用，完成后自动重启。"
          onClose={() => setConfirmUpdate(false)}
          footer={
            <>
              <button className="btn ghost" onClick={() => setConfirmUpdate(false)}>
                取消
              </button>
              <button
                className="btn primary"
                onClick={() => {
                  setConfirmUpdate(false);
                  onAutoUpdate(asset.url);
                }}
              >
                <Icon name="download" size={14} />
                下载并安装
              </button>
            </>
          }
        >
          <div className="muted">
            当前版本 {updateInfo.current} → 新版本 {updateInfo.latest}。更新期间应用会退出，完成后自动重新打开。
          </div>
          <div className="field-hint">
            如果应用没有写入权限（例如直接从 DMG 运行），会提示改用“仅下载”。
          </div>
        </Modal>
      )}

      {confirmRemoveShell && (
        <Modal
          title="撤销 Shell 集成？"
          subtitle="会从 shell 配置文件中移除 pyenv-desk 添加的那段内容。"
          onClose={() => setConfirmRemoveShell(false)}
          footer={
            <>
              <button className="btn ghost" onClick={() => setConfirmRemoveShell(false)}>
                取消
              </button>
              <button
                className="btn danger"
                onClick={() => {
                  setConfirmRemoveShell(false);
                  removeShell();
                }}
              >
                <Icon name="trash" size={14} />
                撤销写入
              </button>
            </>
          }
        >
          <div className="mono selectable muted">{shell?.rcPath || "—"}</div>
        </Modal>
      )}

      {notesOpen && updateInfo && (
        <Modal
          title={updateInfo.latest ? `pyenv desk ${updateInfo.latest}` : "更新说明"}
          subtitle="更新说明"
          onClose={() => setNotesOpen(false)}
          wide
          footer={
            <>
              {updateInfo.url && (
                <button className="btn ghost" onClick={() => api.openURL(updateInfo.url)}>
                  打开发布页
                </button>
              )}
              <button className="btn ghost" onClick={() => setNotesOpen(false)}>
                关闭
              </button>
            </>
          }
        >
          <Notes text={updateInfo.notes || "没有更多说明。"} />
        </Modal>
      )}
    </>
  );
}
