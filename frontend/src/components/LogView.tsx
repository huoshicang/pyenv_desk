import { useEffect, useRef } from "react";

interface Props {
  lines: string[];
  running?: boolean;
  emptyText?: string;
}

export function LogView({ lines, running, emptyText = "等待输出…" }: Props) {
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const el = ref.current;
    if (el) el.scrollTop = el.scrollHeight;
  }, [lines.length, running]);

  return (
    <div className="log" ref={ref}>
      {lines.length === 0 && <div className="line muted">{emptyText}</div>}
      {lines.map((line, i) => {
        const lower = line.toLowerCase();
        let cls = "line";
        if (/\b(error|failed|fatal|traceback)\b/.test(lower)) cls += " err";
        else if (/\b(success|installed|activated|created|done)\b/.test(lower)) cls += " ok";
        return (
          <div className={cls} key={i}>
            {line}
          </div>
        );
      })}
    </div>
  );
}
