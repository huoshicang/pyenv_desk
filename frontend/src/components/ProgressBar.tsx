import type { JobProgress } from "../lib/api";

export type ProgressStatus = "running" | "ok" | "error";

interface Props {
  progress?: JobProgress | null;
  status: ProgressStatus;
  fallbackLabel?: string;
}

function clamp(n: number) {
  return Math.max(0, Math.min(100, n));
}

function formatBytes(n: number) {
  if (n >= 1 << 30) return `${(n / (1 << 30)).toFixed(1)} GB`;
  if (n >= 1 << 20) return `${(n / (1 << 20)).toFixed(1)} MB`;
  if (n >= 1 << 10) return `${(n / (1 << 10)).toFixed(1)} KB`;
  return `${n} B`;
}

export function ProgressBar({ progress, status, fallbackLabel }: Props) {
  const label = progress?.label || fallbackLabel || "";
  const isIndeterminate = status === "running" && (!progress || !!progress.indeterminate);
  const percent =
    status === "ok"
      ? 100
      : status === "error" && (!progress || progress.indeterminate)
        ? 100
        : clamp(progress?.percent ?? 0);

  let meta: string;
  if (status === "error") {
    meta = "失败";
  } else if (status === "ok") {
    meta = "已完成";
  } else if (isIndeterminate) {
    meta = progress?.written ? formatBytes(progress.written) : "处理中…";
  } else if (progress?.total && progress.written !== undefined) {
    meta = `${formatBytes(progress.written)} / ${formatBytes(progress.total)} · ${Math.round(percent)}%`;
  } else {
    meta = `${Math.round(percent)}%`;
  }

  return (
    <div className={"progress" + (status === "error" ? " err" : status === "ok" ? " ok" : "")}>
      <div className="progress-head">
        <span className="progress-label">{label}</span>
        <span className="progress-meta">{meta}</span>
      </div>
      <div className="progress-track">
        <div
          className={"progress-fill" + (isIndeterminate ? " indeterminate" : "")}
          style={isIndeterminate ? undefined : { width: `${percent}%` }}
        />
      </div>
    </div>
  );
}
