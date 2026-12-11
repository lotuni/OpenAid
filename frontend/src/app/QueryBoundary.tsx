import type { ReactNode } from "react";
import type { UseQueryResult } from "@tanstack/react-query";
import { ApiError } from "../api/ApiError";
import { StateMessage } from "../ui";

type Props<T> = {
  query: UseQueryResult<T>;
  isEmpty?: (data: T) => boolean;
  emptyMessage?: string;
  /** 空のときの次の行動の説明 */
  emptyDetail?: string;
  loadingMessage?: string;
  children: (data: T) => ReactNode;
};

/**
 * loading / error / empty を共通で扱う。
 * 取得に失敗したら、0 件や空と区別して「再読み込み」を出す(未取得・失敗を 0 件扱いしない)。
 */
export function QueryBoundary<T>({ query, isEmpty, emptyMessage = "データがありません", emptyDetail, loadingMessage = "読み込み中…", children }: Props<T>) {
  if (query.isPending) return <StateMessage kind="loading" message={loadingMessage} />;
  if (query.isError)
    return (
      <StateMessage
        kind="error"
        message="情報を取得できませんでした"
        detail={`${ApiError.from(query.error).message}。時間をおいて再読み込みしてください。`}
        action={{ label: query.isFetching ? "再読み込み中…" : "再読み込み", onClick: () => void query.refetch(), disabled: query.isFetching }}
      />
    );
  if (isEmpty?.(query.data)) return <StateMessage kind="empty" message={emptyMessage} detail={emptyDetail} />;
  return <>{children(query.data)}</>;
}
