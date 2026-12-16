import { Icon } from "./Icon";
import type { StatusInfo } from "../lib/api";

export type Page = "pythons" | "projects" | "venvs" | "settings";

interface Props {
  page: Page;
  onNavigate: (page: Page) => void;
  status: StatusInfo | null;
  versions: number;
  venvs: number;
}

export function Sidebar({ page, onNavigate, status, versions, venvs }: Props) {
  const found = !!status?.pyenvFound;
  return (
    <aside className="sidebar">
      <div className="sidebar-top">
        <div className="brand-mark">
          <Icon name="code" size={14} strokeWidth={2} />
        </div>
        <div className="brand-text">
          <span className="brand-name">pyenv desk</span>
          <span className="brand-sub">{found ? status?.pyenvVersion || "已连接" : "未连接"}</span>
        </div>
      </div>

      <div className="nav-group-label">管理</div>
      <nav className="nav">
        <button
          className={"nav-item" + (page === "pythons" ? " active" : "")}
          onClick={() => onNavigate("pythons")}
        >
          <Icon name="code" size={16} />
          <span>Python 版本</span>
          <span className="nav-count">{versions}</span>
        </button>
        <button
          className={"nav-item" + (page === "projects" ? " active" : "")}
          onClick={() => onNavigate("projects")}
        >
          <Icon name="folder" size={16} />
          <span>项目本地版本</span>
        </button>
        <button
          className={"nav-item" + (page === "venvs" ? " active" : "")}
          onClick={() => onNavigate("venvs")}
        >
          <Icon name="box" size={16} />
          <span>虚拟环境</span>
          <span className="nav-count">{venvs}</span>
        </button>
      </nav>

      <div className="sidebar-spacer" />

      <div className="sidebar-bottom">
        <button
          className={"nav-item" + (page === "settings" ? " active" : "")}
          onClick={() => onNavigate("settings")}
        >
          <Icon name="settings" size={16} />
          <span>设置</span>
        </button>
        <div className={"service" + (found ? "" : " err")}>
          <span className="dot" />
          <span className="service-label">
            {found ? `全局 ${status?.globalVersion || "—"}` : "未检测到 pyenv"}
          </span>
        </div>
      </div>
    </aside>
  );
}
