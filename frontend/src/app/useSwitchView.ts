import { useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "react-router";
import { clearView, selectView } from "../features/view/selection";
import { findView, type ViewKind } from "../features/view/views";

/**
 * 画面の切り替え。前の画面のデータが残らないよう、TanStack Query のキャッシュを消す。
 */
export function useSwitchView() {
  const qc = useQueryClient();
  const navigate = useNavigate();
  return {
    open(kind: ViewKind) {
      qc.clear();
      selectView(kind);
      navigate(findView(kind)!.home);
    },
    backToSelect() {
      qc.clear();
      clearView();
      navigate("/login");
    },
  };
}
