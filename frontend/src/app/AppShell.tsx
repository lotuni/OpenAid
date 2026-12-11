import { Outlet, useLocation, useNavigate } from "react-router";
import { useCurrentView } from "../features/view/selection";
import { Button, Layout, type IconName } from "../ui";
import { useSwitchView } from "./useSwitchView";

/** サービス名(正式名称が別途決まったらここを変える) */
export const SERVICE_NAME = "OpenAid";
const TAGLINE = "災害支援プラットフォーム(XRPL / RLUSD)";

/** ナビゲーションのアイコン(パスごと) */
const ICONS: Record<string, IconName> = {
  "/admin/disasters": "disaster",
  "/admin/projects": "list",
  "/admin/projects/new": "plus",
  "/donor/projects": "donate",
  "/me/grants": "home",
};

/** 選んだ画面に共通の枠。サイドバー(被支援者はスマホ向けの上部バー)にナビゲーションと利用者、「画面選択に戻る」を出す */
export function AppShell() {
  const view = useCurrentView();
  const { backToSelect } = useSwitchView();
  const navigate = useNavigate();
  const { pathname } = useLocation();
  return (
    <Layout
      title={SERVICE_NAME}
      tagline={TAGLINE}
      variant={view?.kind === "resident" ? "mobile" : "sidebar"}
      nav={(view?.nav ?? []).map((n) => ({
        label: n.label,
        icon: ICONS[n.path] ?? "list",
        active: pathname === n.path,
        onClick: () => navigate(n.path),
      }))}
      user={view?.userLabel}
      footerAction={
        view && (
          <Button variant="inverse" onClick={backToSelect}>
            画面選択に戻る
          </Button>
        )
      }
    >
      <Outlet />
    </Layout>
  );
}
