import { useCallback, useEffect, useRef, useState } from "react";
import { Sidebar, type Page } from "./components/Sidebar";
import { StatusBar, type StatusMessage } from "./components/StatusBar";
import { LogView } from "./components/LogView";
import { ProgressBar } from "./components/ProgressBar";
import { Modal } from "./components/Modal";
import { Icon } from "./components/Icon";
import {
  api,
  EventsOn,
  type AppSettings,
  type JobDone,
  type JobLog,
  type JobProgress,
  type PythonVersion,
  type StatusInfo,
  type VenvInfo,
  type VenvRequest,
} from "./lib/api";
import { Pythons } from "./pages/Pythons";
import { Projects } from "./pages/Projects";
import { Virtualenvs } from "./pages/Virtualenvs";
import { Settings } from "./pages/Settings";

const PAGE_LABEL: Record<Page, string> = {
  pythons: "Python 版本",
  projects: "项目本地版本",
  venvs: "虚拟环境",
  settings: "设置",
};

interface JobState {
  id: string;
  kind: string;
  title: string;
  lines: string[];
  running: boolean;
  done: boolean;
  error?: string;
  progress?: JobProgress | null;
}

const EMPTY_SETTINGS = {
  pyenvRoot: "",
  venvsDir: "",
  theme: "system",
  importedVenvs: [],
  updateFeed: "",
  pipIndexUrl: "",
  pythonBuildMirror: "",
} as AppSettings;

export function App() {
  const [page, setPage] = useState<Page>("pythons");
  const [status, setStatus] = useState<StatusInfo | null>(null);
  const [installed, setInstalled] = useState<PythonVersion[]>([]);
  const [venvs, setVenvs] = useState<VenvInfo[]>([]);
  const [settings, setSettings] = useState<AppSettings>(EMPTY_SETTINGS);
  const [message, setMessage] = useState<StatusMessage | null>(null);
  const [job, setJob] = useState<JobState | null>(null);
  const [fullscreen, setFullscreen] = useState(false);
  const [packagesRev, setPackagesRev] = useState(0);
  const [projectDir, setProjectDir] = useState("");

  const timer = useRef<number | undefined>(undefined);
  const onDoneRef = useRef<((ok: boolean, error?: string) => void) | null>(null);

  const notify = useCallback((text: string, kind: StatusMessage["kind"]) => {
    setMessage({ text, kind });
    if (timer.current) window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => setMessage(null), 4500);
  }, []);

  const loadAll = useCallback(async () => {
    try {
      setStatus(await api.status());
    } catch {
      /* ignore */
    }
    try {
      setInstalled(await api.installed());
    } catch {
      setInstalled([]);
    }
    try {
      setVenvs(await api.venvs());
    } catch {
      /* ignore */
    }
    try {
      setSettings(await api.getSettings());
    } catch {
      /* ignore */
    }
  }, []);

  useEffect(() => {
    loadAll();
    return () => {
      if (timer.current) window.clearTimeout(timer.current);
    };
  }, [loadAll]);

  useEffect(() => {
    api
      .isFullscreen()
      .then(setFullscreen)
      .catch(() => undefined);
  }, []);

  useEffect(() => {
    api
      .guardNotice()
      .then((notice) => {
        if (notice) notify(notice, "ok");
      })
      .catch(() => undefined);
  }, [notify]);

  useEffect(() => {
    const offLog = EventsOn("job:log", (data: JobLog) => {
      setJob((prev) => {
        if (!prev || !prev.running) return prev;
        if (prev.id && data.jobId !== prev.id) return prev;
        return { ...prev, lines: [...prev.lines, data.line] };
      });
    });
    const offProgress = EventsOn("job:progress", (data: JobProgress) => {
      setJob((prev) => {
        if (!prev || !prev.running) return prev;
        if (prev.id && data.jobId !== prev.id) return prev;
        return { ...prev, progress: data };
      });
    });
    const offDone = EventsOn("job:done", (data: JobDone) => {
      setJob((prev) => {
        if (!prev) return prev;
        if (prev.id && data.jobId !== prev.id) return prev;
        return { ...prev, running: false, done: true, error: data.ok ? undefined : data.error || "失败" };
      });
      const cb = onDoneRef.current;
      onDoneRef.current = null;
      if (cb) cb(data.ok, data.error);
    });
    return () => {
      offLog();
      offProgress();
      offDone();
    };
  }, []);

  useEffect(() => {
    const media = window.matchMedia("(prefers-color-scheme: dark)");
    const apply = () => {
      const theme = settings.theme;
      const dark = theme === "dark" || (theme === "system" && media.matches);
      document.documentElement.setAttribute("data-theme", dark ? "dark" : "light");
    };
    apply();
    media.addEventListener("change", apply);
    return () => media.removeEventListener("change", apply);
  }, [settings.theme]);

  const runJob = useCallback(
    async (
      kind: string,
      title: string,
      launcher: () => Promise<string>,
      onDone?: (ok: boolean, error?: string) => void
    ) => {
      setJob({ id: "", kind, title, lines: [], running: true, done: false, progress: null });
      onDoneRef.current = onDone ?? null;
      try {
        const id = await launcher();
        setJob((prev) => (prev ? { ...prev, id } : prev));
      } catch (e) {
        setJob((prev) => (prev ? { ...prev, running: false, done: true, error: String(e) } : prev));
        onDoneRef.current = null;
        onDone?.(false, String(e));
      }
    },
    []
  );

  function handleInstall(version: string) {
    runJob(
      "install",
      `正在安装 Python ${version}`,
      () => api.installPython(version),
      (ok, error) => {
        notify(ok ? `已安装 Python ${version}` : error || `安装 ${version} 失败`, ok ? "ok" : "err");
        loadAll();
      }
    );
  }

  function handleUninstall(version: string) {
    runJob(
      "uninstall",
      `正在卸载 Python ${version}`,
      () => api.uninstallPython(version),
      (ok, error) => {
        notify(ok ? `已卸载 Python ${version}` : error || `卸载 ${version} 失败`, ok ? "ok" : "err");
        loadAll();
      }
    );
  }

  async function handleSetGlobal(version: string) {
    try {
      await api.setGlobal(version);
      await loadAll();
      notify(`全局 Python 已切换为 ${version}`, "ok");
    } catch (e) {
      notify(String(e), "err");
    }
  }

  async function handleSetLocal(dir: string, version: string) {
    try {
      await api.setLocal(dir, version);
      notify(`已在 ${dir} 固定 ${version}`, "ok");
    } catch (e) {
      notify(String(e), "err");
    }
  }

  async function handleClearLocal(dir: string) {
    try {
      await api.clearLocal(dir);
      await loadAll();
      notify(`已清除 ${dir} 的本地版本设置`, "ok");
    } catch (e) {
      notify(String(e), "err");
    }
  }

  function handleCreateVenv(req: VenvRequest, activate: boolean) {
    runJob(
      "venv",
      `正在创建 ${req.target}`,
      () => api.createVenv(req),
      (ok, error) => {
        if (!ok) {
          notify(error || "创建虚拟环境失败", "err");
          return;
        }
        notify(
          req.packages.length > 0
            ? `虚拟环境已创建，软链继承 ${req.packages.length} 个包`
            : "虚拟环境已创建",
          "ok"
        );
        loadAll();
        if (activate) {
          api
            .openTerminal(req.target)
            .then(() => notify("已打开终端并激活虚拟环境", "ok"))
            .catch((e) => notify(String(e), "err"));
        }
      }
    );
  }

  async function handleDeleteVenv(path: string) {
    try {
      await api.deleteVenv(path);
      await loadAll();
      notify("虚拟环境已删除", "ok");
    } catch (e) {
      notify(String(e), "err");
    }
  }

  function handleCloneVenv(path: string, target: string) {
    runJob(
      "clone",
      `正在复制虚拟环境到 ${target}`,
      () => api.cloneVenv(path, target),
      (ok, error) => {
        notify(ok ? `已复制到 ${target}` : error || "复制虚拟环境失败", ok ? "ok" : "err");
        loadAll();
      }
    );
  }

  async function handleRenameVenv(path: string, newName: string) {
    try {
      await api.renameVenv(path, newName);
      await loadAll();
      notify(`虚拟环境已重命名为 ${newName}`, "ok");
    } catch (e) {
      notify(String(e), "err");
    }
  }

  async function handleSwitchVenvBase(path: string, version: string) {
    try {
      await api.switchVenvBase(path, version);
      await loadAll();
      notify(`已切换基础 Python 为 ${version}`, "ok");
    } catch (e) {
      notify(String(e), "err");
    }
  }

  async function handleRemoveVenv(path: string) {
    try {
      await api.removeVenv(path);
      await loadAll();
      notify("已从列表移除（磁盘文件保留）", "ok");
    } catch (e) {
      notify(String(e), "err");
    }
  }

  async function handleImportVenv() {
    const dir = await api.chooseDirectory("选择虚拟环境目录（如项目下的 .venv）");
    if (!dir) return;
    try {
      await api.importVenv(dir);
      await loadAll();
      notify("已添加现有虚拟环境", "ok");
    } catch (e) {
      notify(String(e), "err");
    }
  }

  function handleInstallPackages(path: string, specs: string[]) {
    const label = specs.join(" ");
    runJob(
      "pip",
      `正在安装 ${label}`,
      () => api.installPackages(path, specs),
      (ok, error) => {
        notify(ok ? `已安装 ${label}` : error || "安装失败", ok ? "ok" : "err");
        if (ok) setPackagesRev((n) => n + 1);
      }
    );
  }

  function handleUninstallPackage(path: string, name: string) {
    runJob(
      "pip",
      `正在卸载 ${name}`,
      () => api.uninstallPackage(path, name),
      (ok, error) => {
        notify(ok ? `已卸载 ${name}` : error || "卸载失败", ok ? "ok" : "err");
        if (ok) setPackagesRev((n) => n + 1);
      }
    );
  }

  function handleInstallRequirements(path: string, file: string) {
    runJob(
      "pip",
      "正在安装 requirements.txt 依赖",
      () => api.installRequirements(path, file),
      (ok, error) => {
        notify(ok ? "依赖安装完成" : error || "依赖安装失败", ok ? "ok" : "err");
        if (ok) setPackagesRev((n) => n + 1);
      }
    );
  }

  async function handleExportRequirements(path: string) {
    try {
      const dest = await api.chooseSaveFile("导出 requirements.txt", "requirements.txt");
      if (!dest) return;
      const saved = await api.exportRequirements(path, dest);
      notify(`已导出到 ${saved}`, "ok");
    } catch (e) {
      notify(String(e), "err");
    }
  }

  async function handleCancelJob() {
    if (!job?.id) return;
    try {
      await api.cancelJob(job.id);
    } catch (e) {
      notify(String(e), "err");
    }
  }

  async function handleSaveSettings(next: AppSettings) {
    try {
      await api.saveSettings(next);
      setSettings(next);
      notify("设置已保存", "ok");
      await loadAll();
    } catch (e) {
      notify(String(e), "err");
    }
  }

  function handleInstallPyenv() {
    runJob(
      "pyenv",
      "正在安装 pyenv",
      () => api.installPyenv(),
      (ok, error) => {
        notify(ok ? "pyenv 安装完成" : error || "pyenv 安装失败", ok ? "ok" : "err");
        loadAll();
      }
    );
  }

  function handleUpdatePyenv() {
    runJob(
      "pyenv-update",
      "正在更新 pyenv",
      () => api.updatePyenv(),
      (ok, error) => {
        notify(ok ? "pyenv 已更新" : error || "更新 pyenv 失败", ok ? "ok" : "err");
        loadAll();
      }
    );
  }

  function handleUninstallPyenv() {
    runJob(
      "pyenv-uninstall",
      "正在卸载 pyenv",
      () => api.uninstallPyenv(),
      (ok, error) => {
        notify(ok ? "pyenv 已卸载" : error || "卸载 pyenv 失败", ok ? "ok" : "err");
        loadAll();
      }
    );
  }

  function handleDownloadUpdate(url: string) {
    runJob(
      "download",
      "正在下载新版安装包",
      () => api.downloadUpdate(url),
      (ok, error) => {
        notify(ok ? "已下载到 Downloads，正在打开" : error || "下载失败", ok ? "ok" : "err");
      }
    );
  }

  function handleInstallUpdate(url: string) {
    runJob(
      "update",
      "正在下载并安装更新",
      () => api.installUpdate(url),
      (ok, error) => {
        if (!ok) notify(error || "更新失败", "err");
      }
    );
  }

  async function toggleFullscreen() {
    try {
      setFullscreen(await api.toggleFullscreen());
    } catch {
      /* ignore */
    }
  }

  return (
    <div className="app">
      <Sidebar
        page={page}
        onNavigate={setPage}
        status={status}
        versions={installed.length}
        venvs={venvs.length}
      />
      <main className="main">
        <header className="topbar">
          <div className="crumb">
            <span className="ancestor">pyenv desk</span>
            <span className="sep">/</span>
            <span className="current">{PAGE_LABEL[page]}</span>
          </div>
          <div className="topbar-actions">
            <button
              className="btn ghost icon"
              title={fullscreen ? "退出全屏 (⌃⌘F)" : "进入全屏 (⌃⌘F)"}
              onClick={toggleFullscreen}
            >
              <Icon name={fullscreen ? "contract" : "expand"} size={15} />
            </button>
          </div>
        </header>

        <div className="content">
          <div className="content-inner">
            {page === "pythons" && (
              <Pythons
                status={status}
                installed={installed}
                busy={!!job?.running}
                onRefresh={loadAll}
                onInstall={handleInstall}
                onUninstall={handleUninstall}
                onSetGlobal={handleSetGlobal}
                onSetLocal={handleSetLocal}
                onInstallPyenv={handleInstallPyenv}
              />
            )}
            {page === "projects" && (
              <Projects
                installed={installed}
                busy={!!job?.running}
                projectDir={projectDir}
                onProjectDirChange={setProjectDir}
                onSetLocal={handleSetLocal}
                onClearLocal={handleClearLocal}
                onGoInstall={() => setPage("pythons")}
              />
            )}
            {page === "venvs" && (
              <Virtualenvs
                venvs={venvs}
                installed={installed}
                settings={settings}
                busy={!!job?.running}
                packagesRev={packagesRev}
                onRefresh={loadAll}
                onCreate={handleCreateVenv}
                onDelete={handleDeleteVenv}
                onClone={handleCloneVenv}
                onRename={handleRenameVenv}
                onSwitchBase={handleSwitchVenvBase}
                onImport={handleImportVenv}
                onRemove={handleRemoveVenv}
                onInstallPackages={handleInstallPackages}
                onUninstallPackage={handleUninstallPackage}
                onInstallRequirements={handleInstallRequirements}
                onExportRequirements={handleExportRequirements}
              />
            )}
            {page === "settings" && (
              <Settings
                settings={settings}
                status={status}
                busy={!!job?.running}
                onSave={handleSaveSettings}
                notify={notify}
                onUpdatePyenv={handleUpdatePyenv}
                onUninstallPyenv={handleUninstallPyenv}
                onDownload={handleDownloadUpdate}
                onAutoUpdate={handleInstallUpdate}
              />
            )}
          </div>
        </div>

        <StatusBar message={message} platform={status?.platform} />
      </main>

      {job && (
        <Modal
          title={job.title}
          subtitle={
            job.running ? "运行中 —— 下方实时输出。" : job.error ? "已完成，但有错误。" : "已完成。"
          }
          onClose={() => setJob(null)}
          wide
          footer={
            <>
              {job.running && <span className="spinner" style={{ marginRight: "auto" }} />}
              {job.running && job.id && (
                <button className="btn danger" onClick={handleCancelJob}>
                  取消
                </button>
              )}
              <button className="btn ghost" onClick={() => setJob(null)}>
                {job.running ? "隐藏" : "关闭"}
              </button>
            </>
          }
        >
          {job.error && (
            <div className="alert">
              <Icon name="alert" size={16} />
              <div className="alert-body">{job.error}</div>
            </div>
          )}
          <ProgressBar
            progress={job.progress}
            status={job.running ? "running" : job.error ? "error" : "ok"}
            fallbackLabel={job.title}
          />
          <LogView lines={job.lines} running={job.running} />
        </Modal>
      )}
    </div>
  );
}

export default App;
