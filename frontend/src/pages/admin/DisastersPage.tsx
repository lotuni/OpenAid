import { useState } from "react";
import { useNavigate } from "react-router";
import type { Disaster } from "../../api/types";
import { QueryBoundary } from "../../app/QueryBoundary";
import { formatDateTime } from "../../features/common/model";
import { useDisasters } from "../../features/disasters/queries";
import { Button, Card, Field, Select, Table, type Column } from "../../ui";

/** /admin/disasters: 災害一覧。地域で絞り込み、各災害からプロジェクト作成へ進める */
export function DisastersPage() {
  const [region, setRegion] = useState("");
  const allDisasters = useDisasters();
  const query = useDisasters(region || undefined);
  const regions = [...new Set(allDisasters.data?.map((disaster) => disaster.region))].filter(Boolean).sort();
  const regionOptions = [{ value: "", label: "すべての地域" }, ...regions.map((value) => ({ value, label: value }))];
  const navigate = useNavigate();

  const columns: Column<Disaster>[] = [
    { header: "災害名", render: (d) => d.name },
    { header: "地域", render: (d) => d.region },
    { header: "発生日時", render: (d) => formatDateTime(d.observed_at) },
    {
      header: "",
      render: (d) => (
        <Button variant="secondary" onClick={() => navigate(`/admin/projects/new?disaster_id=${encodeURIComponent(d.id)}`)}>
          この災害でプロジェクトを作成
        </Button>
      ),
    },
  ];

  return (
    <Card title="災害一覧">
      <Field label="地域">
        <Select value={region} options={regionOptions} onChange={setRegion} name="region" />
      </Field>
      <QueryBoundary query={query} isEmpty={(d) => d.length === 0} emptyMessage="該当する災害はありません">
        {(disasters) => <Table columns={columns} rows={disasters} rowKey={(d) => d.id} />}
      </QueryBoundary>
    </Card>
  );
}
