## pyenv desk 0.2.15

- **自动检测项目 requirements.txt**：虚拟环境所在目录（如 `.venv` 的上级目录）有 `requirements.txt` 时，包管理里直接显示「从 requirements.txt 安装」
- 移除手动选择文件的对话框

---

### 0.2.14

- **虚拟环境行操作收进「更多」菜单**：克隆 / 切换版本 / 重命名 / 删除（导入环境为“从列表移除”）统一放到 ⋯ 菜单，列表更清爽
- 菜单自动判断向上/向下展开，滚动或按 Esc 自动关闭

---

### 0.2.13

- **切换虚拟环境基础版本**：在虚拟环境列表点「切换版本」，把环境切换到同系列（3.14.x）的其他已安装 pyenv 版本，已安装的包保留
- 更新 `pyvenv.cfg`（home / version / executable / command），替换环境中的 python 解释器（复制或软链）
- 切换后校验解释器可运行，失败自动回滚配置和解释器
- 跨系列切换会被拒绝并提示新建虚拟环境

---

### 0.2.12

- **任务进度条**：下载、安装 Python、更新应用等后台任务显示百分比 / 已下载字节（`job:progress`）
- **Python 源码预下载与镜像加速**：解析 python-build 定义、按校验和验证后缓存到 pyenv `cache/`，通过 `PYTHON_BUILD_CACHE_PATH` 让 pyenv 直接复用；支持 `PYTHON_BUILD_MIRROR_URL` 镜像
- 安装 Python 时区分“下载源码包”和“解压编译”阶段进度
- 下载改为临时文件 + 原子替换，失败自动清理

---

### 0.2.11

- **项目本地版本独立页面**：从 Python 版本页拆出，放在虚拟环境上方；页面写清 `.python-version` 的作用、版本被卸载后会失效，以及完整使用步骤
- **更新保护**：更新 pyenv 或应用前自动备份已安装的 Python 版本，更新后/重启后校验并自动恢复缺失版本；备份失败会取消更新
- **自动备份**：安装/卸载 Python 后和应用启动时自动刷新备份，备份存放在 `PythonVersionBackup`，避免被清理工具误删
- **设置提醒**：使用 App Cleaner 等工具更新/卸载时务必取消勾选 `~/.pyenv`
- **防误删**：删除/重命名虚拟环境时拒绝 pyenv 解释器目录；全局版本缺失时明确提示并可一键重装
- `pyenv versions` 返回非零但仍有输出时不再清空版本列表

---

### 0.2.10

- **克隆 / 重命名虚拟环境**：克隆为独立副本（复制全部包），重命名时自动更新 activate 等脚本中的路径
- **项目本地版本**：选择项目文件夹即可读取 `.python-version`（向上查找），显示是否已安装，并可直接切换或清除
- **Shell 集成检测与撤销**：设置页显示是否已写入，并支持确认后一键撤销
- 设置页在 pyenv 路径变化后自动刷新 Shell 集成状态

---

### 0.2.9

- **一键更新**：下载并安装新版本，自动替换当前应用并重启
- 保留“仅下载”选项
- 更新前检查写入权限、App Translocation、开发构建，避免装坏

---

### 0.2.8

- **虚拟环境包管理**：查看已安装包、安装/卸载包、从 `requirements.txt` 安装、导出 `requirements.txt`
- 后台任务支持**取消**（终止整个进程组）
- **虚拟环境健康检查**：解释器缺失、基础版本缺失、软链断链提示
- 设置新增 **pip 镜像** 与 **Python 源码镜像**（`PYTHON_BUILD_MIRROR_URL`）
- 包列表优先使用 `pip list --format=json`（命令行），失败时回退
- 弹窗按 Esc 只关闭最上层

---

### 0.2.7

- pyenv / brew 的查找改为**命令行**：通过登录 shell 的 `whence -p` / `type -P` 解析，不再枚举候选目录
- Python 版本列表使用 `pyenv versions --bare`，根目录使用 `pyenv root`
- 未找到 pyenv 时提示更明确

---

### 0.2.6

- 安全：卸载 git 安装的 pyenv 时，如果 `versions` 里还有 Python 版本，会**拒绝删除**以避免误删
- 其余同 0.2.5

---

### 0.2.5

- 更新说明改为**弹窗查看**，不再直接铺在设置页
- 新增 **下载安装包**：直接下载当前平台安装包到 `Downloads`，macOS 自动挂载 DMG
- 导入现有环境：自动识别项目下的 `.venv` / `venv` / conda（同 0.2.4）

---

### 0.2.4

- 修复：导入现有环境时，选到项目根目录会自动识别其中的 `.venv` / `venv` / `env`
- 支持从 `bin/` 等子目录向上定位环境根目录
- 支持导入 conda 环境（没有 `pyvenv.cfg` 也能识别）
- 导入失败时给出更明确的提示

---

### 0.2.3

- 更新检查改为**并发请求**（项目站点 / GitHub API / Atom），谁先成功用谁，避免被慢源拖住
- 其余同 0.2.2

---

### 0.2.2

- 修复：更新检查在网络波动时超时（自动尝试项目站点 manifest → GitHub API → Atom）
- 默认更新源改为项目站点 `https://pyenv.tututu.icu/version.json`
- 更新失败时给出更明确的提示
- 下载页链接优先使用 GitHub 网页地址

---

### 0.2.1

- 修复：Homebrew 安装的 pyenv 在从 Finder 启动时检测不到（GUI 的 PATH 不含 `/opt/homebrew/bin`）
- 修复：pyenv 根目录误选为 `~/.pyenv/versions` 时自动纠正为 `~/.pyenv`
- 修复：安装 / 更新 / 卸载 pyenv 使用绝对 Homebrew 路径
- 修复：Shell 集成使用实际的 pyenv 二进制路径
- 检测失败时提示常见安装位置

---

### 0.2.0

- 界面中文化，沿用 Magpie 桌面主题（明 / 暗）
- pyenv 安装、更新、卸载（自动识别 Homebrew / git）
- Python 版本安装、切换全局、设为本地、卸载
- 虚拟环境：新建、导入现有环境、按需软链继承包
- 应用版本与更新检查
- 修复 macOS 全屏

### 安装

- **macOS**：下载对应架构的 DMG（Apple 芯片选 `arm64`，Intel 选 `amd64`），
  打开后把 `pyenv desk.app` 拖入 Applications。
- **Windows**：解压 `pyenv-desk-windows-amd64.zip`，运行 `pyenv-desk.exe`。

首次启动若提示“无法验证开发者”，到「系统设置 → 隐私与安全性」选择“仍要打开”。

### 校验

下载目录中的 `SHA256SUMS.txt` 可用于校验安装包完整性。
