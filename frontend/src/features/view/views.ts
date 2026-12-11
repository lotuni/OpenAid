/**
 * 画面の種類(AGENTS.md ステップ 3)。
 * 認証・ログインは再現しない。/login では「どの画面を使うか」を選ぶだけ。
 * ID は API の creator_id / donor_id にそのまま使う(DESIGN.md の例と同じ ID)。
 */
export type ViewKind = "admin" | "donor" | "resident";

export type ViewDef = {
  kind: ViewKind;
  label: string;
  description: string;
  /** 選んだあとに開く画面 */
  home: string;
  demoUserId: string;
  /** POST /projects の creator_id(管理者のみ) */
  creatorId?: string;
  /** POST /donations の donor_id */
  donorId?: string;
  /** サイドバー下部に出す利用者の表示(デモ用の名前) */
  userLabel: string;
  /** ヘッダーに出すナビゲーション */
  nav: { label: string; path: string }[];
};

export const VIEWS: ViewDef[] = [
  {
    kind: "admin",
    label: "管理者(自治体)",
    description: "プロジェクトを作成する。寄付もできる(自治体として)",
    home: "/admin/disasters",
    demoUserId: "municipality",
    creatorId: "municipality",
    donorId: "municipality",
    userLabel: "デモ自治体(東京都)",
    nav: [
      { label: "災害一覧", path: "/admin/disasters" },
      { label: "プロジェクト一覧", path: "/admin/projects" },
      { label: "プロジェクト作成", path: "/admin/projects/new" },
      { label: "寄付募集一覧", path: "/donor/projects" },
    ],
  },
  {
    kind: "donor",
    label: "ドナー(NPO)",
    description: "募集中のプロジェクトに寄付を作成する",
    home: "/donor/projects",
    demoUserId: "npo",
    donorId: "npo",
    userLabel: "デモドナー(NPO)",
    nav: [{ label: "寄付募集一覧", path: "/donor/projects" }],
  },
  {
    kind: "resident",
    label: "被支援者",
    description: "割り当てられた給付を確認して受け取る",
    home: "/me/grants",
    demoUserId: import.meta.env.VITE_DEMO_RESIDENT_ID?.trim() || "resident-a",
    userLabel: "デモ被支援者",
    nav: [{ label: "支援金の一覧", path: "/me/grants" }],
  },
];

export function findView(kind: string | null): ViewDef | undefined {
  return VIEWS.find((v) => v.kind === kind);
}

/** 管理者はドナー画面も使える(AGENTS.md §2.1「管理者 ⊃ ドナー」) */
export function canOpen(current: ViewKind, required: ViewKind): boolean {
  return current === required || (current === "admin" && required === "donor");
}
