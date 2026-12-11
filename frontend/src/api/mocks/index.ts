/** VITE_USE_MOCK=true のときだけ MSW を起動する */
export async function enableMocking(): Promise<void> {
  if (import.meta.env.VITE_USE_MOCK !== "true") return;
  const { setupWorker } = await import("msw/browser");
  const { handlers } = await import("./handlers");
  await setupWorker(...handlers).start({ onUnhandledFrame: "bypass" });
}
