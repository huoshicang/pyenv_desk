import { Icon } from "./Icon";

export interface StatusMessage {
  text: string;
  kind: "info" | "ok" | "err";
}

interface Props {
  message: StatusMessage | null;
  platform?: string;
}

export function StatusBar({ message, platform }: Props) {
  const kind = message?.kind ?? "info";
  return (
    <footer className="statusbar">
      <Icon
        name={kind === "err" ? "alert" : kind === "ok" ? "check" : "info"}
        size={13}
      />
      <span className={kind === "ok" ? "toast-ok" : kind === "err" ? "toast-err" : ""}>
        {message?.text ?? "就绪"}
      </span>
      <span className="grow" />
      {platform && <span className="mono muted">{platform}</span>}
    </footer>
  );
}
