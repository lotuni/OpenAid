import { createBrowserRouter, Navigate } from "react-router";
import { useCurrentView } from "../features/view/selection";
import { DisastersPage } from "../pages/admin/DisastersPage";
import { ProjectNewPage } from "../pages/admin/ProjectNewPage";
import { ProjectsPage } from "../pages/admin/ProjectsPage";
import { DonatePage } from "../pages/donor/DonatePage";
import { DonationDetailPage } from "../pages/donor/DonationDetailPage";
import { DonorProjectsPage } from "../pages/donor/DonorProjectsPage";
import { ProjectDonationsPage } from "../pages/donor/ProjectDonationsPage";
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
            <DisastersPage />
          </RequireView>
        ),
      },
      {
        path: "/admin/projects",
        element: (
          <RequireView kind="admin">
            <ProjectsPage />
          </RequireView>
        ),
      },
      {
        path: "/admin/projects/new",
        element: (
          <RequireView kind="admin">
            <ProjectNewPage />
          </RequireView>
        ),
      },
      {
        path: "/donor/projects",
        element: (
          <RequireView kind="donor">
            <DonorProjectsPage />
          </RequireView>
        ),
      },
      {
        path: "/donor/projects/:projectId/donations",
        element: (
          <RequireView kind="donor">
            <ProjectDonationsPage />
          </RequireView>
        ),
      },
      {
        path: "/donor/donations/:donationId",
        element: (
          <RequireView kind="donor">
            <DonationDetailPage />
          </RequireView>
        ),
      },
      {
        path: "/donor/projects/:projectId/donate",
        element: (
          <RequireView kind="donor">
            <DonatePage />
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
