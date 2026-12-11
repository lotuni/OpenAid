import { useSyncExternalStore } from "react";
import { findView, type ViewDef, type ViewKind } from "./views";

/**
 * 選んだ画面の種類を localStorage に保存する。
 * ログインの再現ではないので、保持できなくても困らない(読めなければ未選択として扱う)。
 */
const STORAGE_KEY = "ft_xrpl2026.view";
const listeners = new Set<() => void>();

function read(): string | null {
  try {
    return localStorage.getItem(STORAGE_KEY);
  } catch {
    return null;
  }
}

export function getDemoAuthHeaders(): Record<string, string> {
  const userId = findView(read())?.demoUserId;
  return userId ? { Authorization: `Bearer demo-${userId}` } : {};
}

function write(value: string | null) {
  try {
    if (value === null) localStorage.removeItem(STORAGE_KEY);
    else localStorage.setItem(STORAGE_KEY, value);
  } catch {
    // 保存できなくても画面は動く
  }
  listeners.forEach((l) => l());
}

export function selectView(kind: ViewKind): void {
  write(kind);
}

export function clearView(): void {
  write(null);
}

function subscribe(l: () => void) {
  listeners.add(l);
  return () => {
    listeners.delete(l);
  };
}

/** 今選んでいる画面。未選択なら undefined */
export function useCurrentView(): ViewDef | undefined {
  return findView(useSyncExternalStore(subscribe, read, () => null));
}
