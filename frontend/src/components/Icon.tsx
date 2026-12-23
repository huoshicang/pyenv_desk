import type { ReactNode, CSSProperties } from "react";

export type IconName =
  | "code"
  | "box"
  | "settings"
  | "plus"
  | "trash"
  | "chevron"
  | "folder"
  | "play"
  | "copy"
  | "check"
  | "alert"
  | "refresh"
  | "terminal"
  | "search"
  | "x"
  | "info"
  | "link"
  | "download"
  | "expand"
  | "contract"
  | "more";

const PATHS: Record<IconName, ReactNode> = {
  code: (
    <>
      <path d="M5.5 5.5 2.5 8l3 2.5" />
      <path d="m10.5 5.5 3 2.5-3 2.5" />
    </>
  ),
  box: (
    <>
      <path d="M8 1.8 13.3 4.6v6.8L8 14.2 2.7 11.4V4.6L8 1.8Z" />
      <path d="M2.9 4.7 8 7.4l5.1-2.7" />
      <path d="M8 7.4v6.6" />
    </>
  ),
  settings: (
    <>
      <circle cx="8" cy="8" r="2.1" />
      <path d="M8 1.8v1.6M8 12.6v1.6M1.8 8h1.6M12.6 8h1.6M3.6 3.6l1.1 1.1M11.3 11.3l1.1 1.1M12.4 3.6l-1.1 1.1M4.7 11.3l-1.1 1.1" />
    </>
  ),
  plus: <path d="M8 3.2v9.6M3.2 8h9.6" />,
  trash: (
    <>
      <path d="M2.8 4.3h10.4" />
      <path d="M6.3 4.3V3a.8.8 0 0 1 .8-.8h1.8a.8.8 0 0 1 .8.8v1.3" />
      <path d="M4.2 4.3l.6 8.5a1 1 0 0 0 1 .9h4.4a1 1 0 0 0 1-.9l.6-8.5" />
    </>
  ),
  chevron: <path d="m4.5 6.2 3.5 3.6 3.5-3.6" />,
  folder: <path d="M1.9 4.4a1 1 0 0 1 1-1h2.7l1.3 1.5h5.2a1 1 0 0 1 1 1v5.7a1 1 0 0 1-1 1H2.9a1 1 0 0 1-1-1V4.4Z" />,
  play: <path d="M5 3.4 12.2 8 5 12.6V3.4Z" />,
  copy: (
    <>
      <rect x="5.4" y="5.4" width="8.2" height="8.2" rx="1.6" />
      <path d="M3.2 10.4V3.8a1.6 1.6 0 0 1 1.6-1.6h5.6" />
    </>
  ),
  check: <path d="m3.3 8.4 3 3 6.4-6.8" />,
  alert: (
    <>
      <path d="M8 2.6 14 13H2L8 2.6Z" />
      <path d="M8 6.4v3.1" />
      <path d="M8 11.3v.1" />
    </>
  ),
  refresh: (
    <>
      <path d="M13 8a5 5 0 1 1-1.5-3.6" />
      <path d="M13.2 2.4v2.9h-2.9" />
    </>
  ),
  terminal: (
    <>
      <rect x="1.8" y="2.8" width="12.4" height="10.4" rx="1.8" />
      <path d="m4.6 6.3 2 1.7-2 1.7" />
      <path d="M8.2 9.9h3.2" />
    </>
  ),
  search: (
    <>
      <circle cx="7" cy="7" r="4.2" />
      <path d="m10.2 10.2 3 3" />
    </>
  ),
  x: <path d="m4.2 4.2 7.6 7.6M11.8 4.2l-7.6 7.6" />,
  info: (
    <>
      <circle cx="8" cy="8" r="6" />
      <path d="M8 7.2v3.4" />
      <path d="M8 5.1v.1" />
    </>
  ),
  link: (
    <>
      <path d="M6.6 9.4a2.6 2.6 0 0 0 3.7 0l1.9-1.9a2.6 2.6 0 0 0-3.7-3.7l-1 1" />
      <path d="M9.4 6.6a2.6 2.6 0 0 0-3.7 0L3.8 8.5a2.6 2.6 0 0 0 3.7 3.7l1-1" />
    </>
  ),
  download: (
    <>
      <path d="M8 2.4v7.2" />
      <path d="m4.8 6.6 3.2 3.2 3.2-3.2" />
      <path d="M2.8 12.4h10.4" />
    </>
  ),
  expand: (
    <>
      <path d="M9.6 3.4h3v3" />
      <path d="M6.4 12.6h-3v-3" />
      <path d="M12.6 3.4 9 7" />
      <path d="M3.4 12.6 7 9" />
    </>
  ),
  contract: (
    <>
      <path d="M12.6 6.6h-3v-3" />
      <path d="M3.4 9.4h3v3" />
      <path d="M9.6 6.6 13.2 3" />
      <path d="M6.4 9.4 2.8 13" />
    </>
  ),
  more: (
    <>
      <circle cx="3.5" cy="8" r="1" fill="currentColor" stroke="none" />
      <circle cx="8" cy="8" r="1" fill="currentColor" stroke="none" />
      <circle cx="12.5" cy="8" r="1" fill="currentColor" stroke="none" />
    </>
  ),
};

interface IconProps {
  name: IconName;
  size?: number;
  strokeWidth?: number;
  className?: string;
  style?: CSSProperties;
}

export function Icon({ name, size = 16, strokeWidth = 1.6, className, style }: IconProps) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 16 16"
      fill="none"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
      className={className}
      style={style}
      aria-hidden="true"
    >
      {PATHS[name]}
    </svg>
  );
}
