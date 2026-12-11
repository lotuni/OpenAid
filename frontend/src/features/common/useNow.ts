import { useEffect, useState } from "react";

/**
 * 今の時刻(ミリ秒)。初回描画で時刻を固定しないための共通フック。
 * - intervalMs ごとに更新する
 * - タブに戻ったとき(visibilitychange / focus)に更新する
 * - boundaries(受付開始・終了、受け取りの期限など)を渡すと、その時刻ちょうどにも更新する
 */
export function useNow(intervalMs = 30_000, boundaries: number[] = []): number {
  const [now, setNow] = useState(() => Date.now());

  useEffect(() => {
    const tick = () => setNow(Date.now());
    const id = window.setInterval(tick, intervalMs);
    const onVisible = () => {
      if (document.visibilityState === "visible") tick();
    };
    document.addEventListener("visibilitychange", onVisible);
    window.addEventListener("focus", tick);
    return () => {
      window.clearInterval(id);
      document.removeEventListener("visibilitychange", onVisible);
      window.removeEventListener("focus", tick);
    };
  }, [intervalMs]);

  // 次の境界(今より後で最も近い時刻)のちょうどに更新する
  let next: number | undefined;
  for (const b of boundaries) if (b > now && (next === undefined || b < next)) next = b;
  useEffect(() => {
    if (next === undefined) return;
    const id = window.setTimeout(() => setNow(Date.now()), Math.max(0, next - now) + 50);
    return () => window.clearTimeout(id);
  }, [next, now]);

  return now;
}
