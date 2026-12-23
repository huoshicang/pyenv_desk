import * as App from "../../wailsjs/go/main/App";
import * as models from "../../wailsjs/go/models";
import { EventsOn, EventsOff } from "../../wailsjs/runtime/runtime";

export type StatusInfo = models.main.Status;
export type PythonVersion = models.pyenv.Version;
export type VenvInfo = models.venv.Venv;
export type PythonPackage = models.venv.Package;
export type VenvRequest = models.main.VenvRequest;
export type PyenvInstallMethod = models.pyenv.InstallMethod;
export type PyenvManageInfo = models.pyenv.ManageInfo;
export type UpdateInfo = models.update.Info;
export type AppSettings = models.settings.Settings;
export type ActivateInfo = models.main.ActivateInfo;
export type ShellInitInfo = models.main.ShellInitInfo;
export type ProjectVersionInfo = models.main.ProjectVersionInfo;

export interface JobLog {
  jobId: string;
  line: string;
}

export interface JobDone {
  jobId: string;
  ok: boolean;
  error?: string;
}

export interface JobProgress {
  jobId: string;
  percent: number;
  label?: string;
  written?: number;
  total?: number;
  indeterminate?: boolean;
}

export const api = {
  status: () => App.Status() as Promise<StatusInfo>,
  installed: () => App.Installed() as Promise<PythonVersion[]>,
  available: () => App.Available() as Promise<string[]>,
  installPython: (version: string) => App.InstallPython(version),
  uninstallPython: (version: string) => App.UninstallPython(version),
  setGlobal: (version: string) => App.SetGlobal(version),
  setLocal: (dir: string, version: string) => App.SetLocal(dir, version),
  clearLocal: (dir: string) => App.ClearLocal(dir),
  projectVersion: (dir: string) => App.ProjectVersion(dir) as Promise<ProjectVersionInfo>,
  rehash: () => App.Rehash(),
  installPyenv: () => App.InstallPyenv(),
  pyenvInstallMethod: () => App.PyenvInstallMethod() as Promise<PyenvInstallMethod>,
  pyenvManageInfo: () => App.PyenvManageInfo() as Promise<PyenvManageInfo>,
  updatePyenv: () => App.UpdatePyenv(),
  uninstallPyenv: () => App.UninstallPyenv(),
  venvs: () => App.Venvs() as Promise<VenvInfo[]>,
  listPackages: (base: string) => App.ListPackages(base) as Promise<PythonPackage[]>,
  envPackages: (path: string) => App.EnvPackages(path) as Promise<PythonPackage[]>,
  installPackages: (path: string, specs: string[]) => App.InstallPackages(path, specs),
  uninstallPackage: (path: string, name: string) => App.UninstallPackage(path, name),
  installRequirements: (path: string, file: string) => App.InstallRequirements(path, file),
  exportRequirements: (path: string, dest: string) => App.ExportRequirements(path, dest) as Promise<string>,
  chooseFile: (title: string) => App.ChooseFile(title),
  chooseSaveFile: (title: string, defaultName: string) => App.ChooseSaveFile(title, defaultName),
  cancelJob: (id: string) => App.CancelJob(id),
  createVenv: (req: VenvRequest) => App.CreateVenv(req),
  deleteVenv: (path: string) => App.DeleteVenv(path),
  cloneVenv: (path: string, target: string) => App.CloneVenv(path, target),
  renameVenv: (path: string, newName: string) => App.RenameVenv(path, newName) as Promise<string>,
  switchVenvBase: (path: string, version: string) => App.SwitchVenvBase(path, version),
  importVenv: (path: string) => App.ImportVenv(path),
  removeVenv: (path: string) => App.RemoveVenv(path),
  activateInfo: (path: string) => App.ActivateInfo(path) as Promise<ActivateInfo>,
  openTerminal: (path: string) => App.OpenTerminal(path),
  getSettings: () => App.GetSettings() as Promise<AppSettings>,
  guardNotice: () => App.GuardNotice() as Promise<string>,
  saveSettings: (s: AppSettings) => App.SaveSettings(s),
  shellInit: () => App.ShellInit() as Promise<ShellInitInfo>,
  applyShellInit: () => App.ApplyShellInit() as Promise<string>,
  removeShellInit: () => App.RemoveShellInit() as Promise<string>,
  chooseDirectory: (title: string) => App.ChooseDirectory(title),
  copyText: (text: string) => App.CopyText(text),
  isFullscreen: () => App.IsFullscreen() as Promise<boolean>,
  toggleFullscreen: () => App.ToggleFullscreen() as Promise<boolean>,
  appVersion: () => App.AppVersion() as Promise<string>,
  checkForUpdate: (feed: string) => App.CheckForUpdate(feed) as Promise<UpdateInfo>,
  downloadUpdate: (url: string) => App.DownloadUpdate(url),
  installUpdate: (url: string) => App.InstallUpdate(url),
  openURL: (url: string) => App.OpenURL(url),
};

export { EventsOn, EventsOff };
