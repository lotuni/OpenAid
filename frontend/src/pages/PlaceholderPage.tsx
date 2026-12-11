import { Card, Text } from "../ui";

/** 仮の画面。各ステップで本物の画面に置き換える */
export function PlaceholderPage({ title, note }: { title: string; note: string }) {
  return (
    <Card title={title}>
      <Text variant="muted">{note}</Text>
    </Card>
  );
}
