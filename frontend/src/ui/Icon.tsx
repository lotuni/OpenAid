/** 単色の線アイコン(currentColor)。装飾用なので読み上げない */
export type IconName =
  | "home"
  | "disaster"
  | "list"
  | "donate"
  | "dashboard"
  | "building"
  | "user"
  | "menu"
  | "close"
  | "search"
  | "plus"
  | "copy"
  | "trash"
  | "edit"
  | "refresh"
  | "chevron"
  | "warning"
  | "arrow";

const PATHS: Record<IconName, string> = {
  home: "M3 11l9-7 9 7v9a1 1 0 0 1-1 1h-5v-6H9v6H4a1 1 0 0 1-1-1z",
  disaster: "M4 20V9l8-5 8 5v11M9 20v-6h6v6M4 13h16",
  list: "M4 5h16v14H4zM8 9h8M8 13h8M8 17h5",
  donate: "M12 20.5s-7.5-4.6-7.5-10.2A4.3 4.3 0 0 1 12 7.6a4.3 4.3 0 0 1 7.5 2.7c0 5.6-7.5 10.2-7.5 10.2z",
  dashboard: "M4 20h16M7 16V10M12 16V6M17 16v-4",
  building: "M3 21h18M5 21V8l7-5 7 5v13M9 21v-5h6v5",
  user: "M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8zM4 21a8 8 0 0 1 16 0",
  menu: "M4 6h16M4 12h16M4 18h16",
  close: "M6 6l12 12M18 6L6 18",
  search: "M11 18a7 7 0 1 0 0-14 7 7 0 0 0 0 14zM21 21l-5-5",
  plus: "M12 5v14M5 12h14",
  copy: "M9 9h11v11H9zM5 15H4V4h11v1",
  trash: "M4 7h16M10 11v6M14 11v6M6 7l1 13h10l1-13M9 7V4h6v3",
  edit: "M4 20h4l11-11-4-4L4 16zM14 6l4 4",
  refresh: "M20 11a8 8 0 1 0-2.3 5.7M20 5v6h-6",
  chevron: "M9 6l6 6-6 6",
  warning: "M12 3l10 18H2zM12 10v5M12 18h.01",
  arrow: "M5 12h14M13 6l6 6-6 6",
};

export function Icon({ name, size = 20 }: { name: IconName; size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={2} strokeLinecap="round" strokeLinejoin="round" aria-hidden="true" focusable="false">
      <path d={PATHS[name]} />
    </svg>
  );
}
