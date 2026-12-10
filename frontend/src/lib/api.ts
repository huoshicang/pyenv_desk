import * as App from "../../wailsjs/go/main/App";
import * as models from "../../wailsjs/go/models";
import { EventsOn, EventsOff } from "../../wailsjs/runtime/runtime";

export type StatusInfo = models.main.Status;
export type PythonVersion = models.pyenv.Version;
export type VenvInfo = models.venv.Venv;
export type PythonPackage = models.venv.Package;
export type VenvRequest = models.main.VenvRequest;
export type AppSettings = models.settings.Settings;
export type ActivateInfo = models.main.ActivateInfo;
export type ShellInitInfo = models.main.ShellInitInfo;

export interface JobLog {
  jobId: string;
  line: string;
}

export interface JobDone {
  jobId: string;
  ok: boolean;
  error?: string;
}

export const api = {
  status: () => App.Status() as Promise<StatusInfo>,
  installed: () => App.Installed() as Promise<PythonVersion[]>,
  available: () => App.Available() as Promise<string[]>,
  installPython: (version: string) => App.InstallPython(version),
  uninstallPython: (version: string) => App.UninstallPython(version),
  setGlobal: (version: string) => App.SetGlobal(version),
  setLocal: (dir: string, version: string) => App.SetLocal(dir, version),
  rehash: () => App.Rehash(),
  venvs: () => App.Venvs() as Promise<VenvInfo[]>,
  listPackages: (base: string) => App.ListPackages(base) as Promise<PythonPackage[]>,
  createVenv: (req: VenvRequest) => App.CreateVenv(req),
  deleteVenv: (path: string) => App.DeleteVenv(path),
  activateInfo: (path: string) => App.ActivateInfo(path) as Promise<ActivateInfo>,
  openTerminal: (path: string) => App.OpenTerminal(path),
  getSettings: () => App.GetSettings() as Promise<AppSettings>,
  saveSettings: (s: AppSettings) => App.SaveSettings(s),
  shellInit: () => App.ShellInit() as Promise<ShellInitInfo>,
  applyShellInit: () => App.ApplyShellInit() as Promise<string>,
  chooseDirectory: (title: string) => App.ChooseDirectory(title),
  copyText: (text: string) => App.CopyText(text),
};

export { EventsOn, EventsOff };
