import { useEffect, useRef, useState } from "react";
import { Icon } from "./Icon";

export interface Option {
  value: string;
  label: string;
}

interface Props {
  value: string;
  options: Option[];
  onChange: (value: string) => void;
  placeholder?: string;
  disabled?: boolean;
  title?: string;
  minWidth?: number;
  up?: boolean;
}

export function PillSelect({
  value,
  options,
  onChange,
  placeholder = "选择",
  disabled,
  title,
  minWidth = 180,
  up,
}: Props) {
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const onDoc = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) setOpen(false);
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        e.stopPropagation();
        setOpen(false);
      }
    };
    document.addEventListener("mousedown", onDoc);
    document.addEventListener("keydown", onKey, true);
    return () => {
      document.removeEventListener("mousedown", onDoc);
      document.removeEventListener("keydown", onKey, true);
    };
  }, [open]);

  const selected = options.find((o) => o.value === value);

  return (
    <div className="pill" ref={ref}>
      <button
        type="button"
        className="pill-btn"
        title={title}
        disabled={disabled}
        onClick={() => setOpen((v) => !v)}
      >
        <span className="value">{selected ? selected.label : placeholder}</span>
        <Icon name="chevron" size={13} />
      </button>
      {open && (
        <div className={up ? "popover up" : "popover"} style={{ minWidth }}>
          {options.length === 0 && <div className="pop-empty">暂无可用项</div>}
          {options.map((o) => (
            <div
              key={o.value}
              className={
                "pop-item" +
                (o.value === value ? " selected" : "")
              }
              onClick={() => {
                onChange(o.value);
                setOpen(false);
              }}
            >
              <span>{o.label}</span>
              {o.value === value && (
                <span className="check">
                  <Icon name="check" size={13} strokeWidth={2} />
                </span>
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
