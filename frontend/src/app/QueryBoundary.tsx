import type { ReactNode } from "react";
import type { UseQueryResult } from "@tanstack/react-query";
import { ApiError } from "../api/ApiError";
import { StateMessage } from "../ui";

type Props<T> = {
  query: UseQueryResult<T>;
  isEmpty?: (data: T) => boolean;
  emptyMessage?: string;
  children: (data: T) => ReactNode;
};

/** loading / error / empty を共通で扱う */
export function QueryBoundary<T>({ query, isEmpty, emptyMessage = "データがありません", children }: Props<T>) {
  if (query.isPending) return <StateMessage kind="loading" message="読み込み中…" />;
  if (query.isError) return <StateMessage kind="error" message={ApiError.from(query.error).message} />;
  if (isEmpty?.(query.data)) return <StateMessage kind="empty" message={emptyMessage} />;
  return <>{children(query.data)}</>;
}
