import { createBrowserRouter, Navigate } from "react-router";
import { useCurrentView } from "../features/view/selection";
import { PlaceholderPage } from "../pages/PlaceholderPage";
import { SelectViewPage } from "../pages/SelectViewPage";
import { AppShell } from "./AppShell";
import { RequireView } from "./RequireView";

/** "/" は選んでいる画面のトップへ。未選択なら画面選択へ */
function RootRedirect() {
  const view = useCurrentView();
  return <Navigate to={view ? view.home : "/login"} replace />;
}

export const router = createBrowserRouter([
  { path: "/", element: <RootRedirect /> },
  { path: "/login", element: <SelectViewPage /> },
  {
    element: <AppShell />,
    children: [
      {
        path: "/admin/disasters",
        element: (
          <RequireView kind="admin">
            <PlaceholderPage title="災害一覧(管理者)" note="ステップ 4 で災害一覧とプロジェクト作成を作る(仮の画面)" />
          </RequireView>
        ),
      },
      {
        path: "/donor/projects",
        element: (
          <RequireView kind="donor">
            <PlaceholderPage title="寄付募集一覧(ドナー)" note="ステップ 5 で寄付募集一覧と寄付作成を作る(仮の画面)" />
          </RequireView>
        ),
      },
      {
        path: "/me/grants",
        element: (
          <RequireView kind="resident">
            <PlaceholderPage title="給付一覧(被支援者)" note="ステップ 7 で給付一覧と受取を作る(仮の画面)" />
          </RequireView>
        ),
      },
    ],
  },
  { path: "*", element: <RootRedirect /> },
]);
