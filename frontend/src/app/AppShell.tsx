import { Outlet, useLocation, useNavigate } from "react-router";
import { useCurrentView } from "../features/view/selection";
import { Button, Layout, NavLinkButton } from "../ui";
import { useSwitchView } from "./useSwitchView";

/** サービス名(正式名称が別途決まったらここを変える) */
export const SERVICE_NAME = "OpenAid";

/** 選んだ画面に共通の枠。ヘッダーにサービス名と今の画面、画面ごとのナビゲーション、「画面選択に戻る」を出す */
export function AppShell() {
  const view = useCurrentView();
  const { backToSelect } = useSwitchView();
  const navigate = useNavigate();
  const { pathname } = useLocation();
  return (
    <Layout
      title={SERVICE_NAME}
      subtitle={view ? `${view.label}の画面` : "災害支援の寄付と給付"}
      actions={
        view && (
          <Button variant="inverse" onClick={backToSelect}>
            画面選択に戻る
          </Button>
        )
      }
      nav={
        view && view.nav.length > 0
          ? view.nav.map((n) => <NavLinkButton key={n.path} label={n.label} active={pathname === n.path} onClick={() => navigate(n.path)} />)
          : undefined
      }
    >
      <Outlet />
    </Layout>
  );
}
