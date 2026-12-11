import { SERVICE_NAME } from "../app/AppShell";
import { useSwitchView } from "../app/useSwitchView";
import { VIEWS } from "../features/view/views";
import { Button, Card, Layout, Stack, Text } from "../ui";

/** /login: どの画面を使うかを選ぶ(認証・ログインは再現しない) */
export function SelectViewPage() {
  const { open } = useSwitchView();
  return (
    <Layout title={SERVICE_NAME}>
      <Text>使う画面を選んでください。</Text>
      {VIEWS.map((v) => (
        <Card key={v.kind} title={v.label}>
          <Stack gap="tight">
            <Text variant="muted">{v.description}</Text>
            <Button onClick={() => open(v.kind)}>この画面を開く</Button>
          </Stack>
        </Card>
      ))}
    </Layout>
  );
}
