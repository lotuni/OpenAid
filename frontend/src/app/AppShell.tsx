import { Outlet } from "react-router";
import { useCurrentView } from "../features/view/selection";
import { Button, Layout, Stack, Text } from "../ui";
import { useSwitchView } from "./useSwitchView";

/** 選んだ画面に共通の枠。ヘッダーに今の画面名と「画面選択に戻る」を出す */
export function AppShell() {
  const view = useCurrentView();
  const { backToSelect } = useSwitchView();
  return (
    <Layout
      title="ft_xrpl2026"
      header={
        <Stack direction="row" gap="tight">
          {view && <Text variant="muted">{view.label}</Text>}
          <Button variant="secondary" onClick={backToSelect}>
            画面選択に戻る
          </Button>
        </Stack>
      }
    >
      <Outlet />
    </Layout>
  );
}
