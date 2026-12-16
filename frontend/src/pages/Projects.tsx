import { useEffect, useState } from "react";
import { Icon } from "../components/Icon";
import { PillSelect } from "../components/PillSelect";
import { api, type ProjectVersionInfo, type PythonVersion } from "../lib/api";

interface Props {
  installed: PythonVersion[];
  busy: boolean;
  projectDir: string;
  onProjectDirChange: (dir: string) => void;
  onSetLocal: (dir: string, version: string) => Promise<void>;
  onClearLocal: (dir: string) => Promise<void>;
  onGoInstall: () => void;
}

export function Projects({
  installed,
  busy,
  projectDir,
  onProjectDirChange,
  onSetLocal,
  onClearLocal,
  onGoInstall,
}: Props) {
  const [info, setInfo] = useState<ProjectVersionInfo | null>(null);
  const [loading, setLoading] = useState(false);
  const [err, setErr] = useState("");
  const [tick, setTick] = useState(0);

  const options = installed.map((v) => ({ value: v.name, label: v.name }));
  const missingVersion = !!info?.version && !info.exists;

  async function load(dir: string) {
    setLoading(true);
    setErr("");
    try {
      setInfo(await api.projectVersion(dir));
    } catch (e) {
      setInfo(null);
      setErr(String(e));
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    if (projectDir) load(projectDir);
    else setInfo(null);
  }, [projectDir, tick]);

  async function chooseProject() {
    const dir = await api.chooseDirectory("选择项目文件夹以读取 .python-version");
    if (dir) onProjectDirChange(dir);
  }

  return (
    <>
      <div className="page-head">
        <div>
          <h1 className="page-title">项目本地版本</h1>
          <p className="page-sub">
            用项目根目录的 .python-version 指定这里使用哪个已安装的 Python。它只切换解释器，不隔离依赖。
          </p>
        </div>
        <div style={{ display: "flex", gap: 8 }}>
          {projectDir && (
            <button
              className="btn ghost icon"
              title="重新读取"
              onClick={() => setTick((t) => t + 1)}
              disabled={busy || loading}
            >
              <Icon name="refresh" size={14} />
            </button>
          )}
          <button className="btn primary" onClick={chooseProject} disabled={busy || loading}>
            <Icon name="folder" size={14} />
            {projectDir ? "更换项目文件夹" : "选择项目文件夹"}
          </button>
        </div>
      </div>

      <div className="group">
        <div className="group-head">
          <span className="group-title">这是什么</span>
        </div>
        <div style={{ padding: 14, display: "flex", flexDirection: "column", gap: 10 }}>
          <div className="muted" style={{ userSelect: "text" }}>
            选择项目文件夹并指定版本后，会写入项目根目录的{" "}
            <span className="mono">.python-version</span>。pyenv 会在该目录及子目录里把{" "}
            <span className="mono">python</span> / <span className="mono">pip</span> 指向这个版本，
            不会复制解释器，也不会创建虚拟环境。
          </div>
          <div className="muted" style={{ userSelect: "text" }}>
            同一个解释器的包是全局共享的：多个项目都用 3.14.7 时，装的包互相可见。需要各项目依赖隔离，
            请到「虚拟环境」基于该版本创建 <span className="mono">.venv</span>。
          </div>
        </div>
      </div>

      <div className="group">
        <div className="group-head">
          <span className="group-title">版本失效说明</span>
        </div>
        <div style={{ padding: 14 }}>
          <div className="alert" style={{ margin: 0 }}>
            <Icon name="alert" size={16} />
            <div className="alert-body">
              <strong>如果 3.14.7 被卸载，.python-version 会失效。</strong>
              <div style={{ marginTop: 4 }}>
                文件本身不会被删除，但它仍指向 3.14.7；此时该目录里的{" "}
                <span className="mono">python</span> / <span className="mono">pip</span> 会报{" "}
                <span className="mono">version `3.14.7' is not installed</span>
                ，shim 也无法正常工作。需要重新安装 3.14.7，或在本页切换到其它已安装版本。
              </div>
            </div>
          </div>
        </div>
      </div>

      <div className="group">
        <div className="group-head">
          <span className="group-title">项目</span>
          {projectDir && (
            <span className="badge muted">
              {projectDir.split(/[\\/]/).filter(Boolean).pop() || projectDir}
            </span>
          )}
        </div>
        <div className="group-body">
          {!projectDir ? (
            <div className="empty" style={{ padding: "26px 20px" }}>
              <div className="empty-icon">
                <Icon name="folder" size={18} />
              </div>
              <div className="empty-title">还没有选择项目</div>
              <div className="empty-sub">
                选择项目文件夹后，会读取其中的 .python-version（也会向上查找父目录）。
              </div>
              <button className="btn primary sm" onClick={chooseProject} disabled={busy}>
                <Icon name="folder" size={13} />
                选择项目文件夹
              </button>
            </div>
          ) : loading ? (
            <div className="row">
              <span className="spinner" />
              <div className="row-main">
                <div className="row-desc">正在读取 .python-version…</div>
              </div>
            </div>
          ) : err ? (
            <div style={{ padding: 12 }}>
              <div className="alert" style={{ margin: 0 }}>
                <Icon name="alert" size={16} />
                <div className="alert-body">{err}</div>
              </div>
            </div>
          ) : (
            info && (
              <>
                <div className="row">
                  <div className="row-icon accent">
                    <Icon name="folder" size={15} />
                  </div>
                  <div className="row-main">
                    <div className="row-name">
                      <span className="name-text">
                        {projectDir.split(/[\\/]/).filter(Boolean).pop() || projectDir}
                      </span>
                    </div>
                    <div className="row-desc mono selectable">{info.dir}</div>
                  </div>
                </div>
                <div className="row">
                  <div className="row-icon">
                    <Icon name="code" size={14} />
                  </div>
                  <div className="row-main">
                    <div className="row-name">
                      {info.version ? (
                        <span className="name-text mono">{info.version}</span>
                      ) : (
                        <span className="name-text muted">未设置 .python-version</span>
                      )}
                      {info.version &&
                        (info.exists ? (
                          <span className="badge ok">已安装</span>
                        ) : (
                          <span className="badge warn">未安装，已失效</span>
                        ))}
                    </div>
                    <div className="row-desc mono selectable">
                      {info.file || "该目录及上级目录都没有 .python-version"}
                    </div>
                  </div>
                  <div className="row-actions">
                    <PillSelect
                      value={info.version}
                      options={options}
                      onChange={async (v) => {
                        await onSetLocal(projectDir, v);
                        await load(projectDir);
                      }}
                      placeholder="固定版本"
                      disabled={busy || installed.length === 0}
                      minWidth={140}
                      title="写入 .python-version"
                    />
                    {info.file && (
                      <button
                        className="btn ghost sm"
                        disabled={busy}
                        onClick={async () => {
                          await onClearLocal(projectDir);
                          await load(projectDir);
                        }}
                      >
                        清除
                      </button>
                    )}
                  </div>
                </div>
              </>
            )
          )}
        </div>
      </div>

      {missingVersion && info && (
        <div className="alert" style={{ marginBottom: 16 }}>
          <Icon name="alert" size={16} />
          <div className="alert-body">
            <strong>项目指定的 {info.version} 未安装。</strong> 这个目录里的 python / pip 会持续报错，
            请重新安装该版本，或在上方切换到其它已安装版本。
            <button
              className="btn primary sm"
              style={{ marginTop: 10 }}
              onClick={onGoInstall}
              disabled={busy}
            >
              <Icon name="download" size={13} />
              去安装 Python
            </button>
          </div>
        </div>
      )}

      <div className="group">
        <div className="group-head">
          <span className="group-title">怎么使用</span>
        </div>
        <div style={{ padding: 14 }}>
          <ol
            style={{
              margin: 0,
              paddingLeft: 18,
              display: "flex",
              flexDirection: "column",
              gap: 8,
              color: "var(--fg-2)",
              fontSize: 12.5,
              userSelect: "text",
            }}
          >
            <li>
              先到「Python 版本」安装需要的解释器，例如 <span className="mono">3.14.7</span>。
            </li>
            <li>回到本页，选择项目文件夹。</li>
            <li>
              用「固定版本」下拉选择版本，写入项目根目录的{" "}
              <span className="mono">.python-version</span>。
            </li>
            <li>
              进入项目目录后，pyenv 会让 <span className="mono">python</span> /{" "}
              <span className="mono">pip</span> 使用该版本。PyCharm 等 IDE 需要把解释器指向{" "}
              <span className="mono selectable">
                ~/.pyenv/versions/{info?.version || "3.14.7"}/bin/python
              </span>
              。
            </li>
            <li>
              需要独立依赖时，到「虚拟环境」页基于该版本创建 <span className="mono">.venv</span>；
              两者可以一起使用。
            </li>
            <li>不再需要固定版本时，点「清除」删除该项目的 .python-version。</li>
          </ol>
        </div>
      </div>
    </>
  );
}
