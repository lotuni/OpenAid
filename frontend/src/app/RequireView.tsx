import type { ReactNode } from "react";
import { Navigate } from "react-router";
import { useCurrentView } from "../features/view/selection";
import { canOpen, type ViewKind } from "../features/view/views";

/**
 * 画面の種類によるガード(認証ではない)。
 * - 未選択なら /login(画面選択)へ
 * - 別の画面を選んでいるなら、その画面のトップへ(管理者はドナー画面も開ける)
 */
export function RequireView({ kind, children }: { kind: ViewKind; children: ReactNode }) {
  const view = useCurrentView();
  if (!view) return <Navigate to="/login" replace />;
  if (!canOpen(view.kind, kind)) return <Navigate to={view.home} replace />;
  return <>{children}</>;
}
