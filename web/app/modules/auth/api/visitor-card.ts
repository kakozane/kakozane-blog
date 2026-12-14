import type { MyVisitorCardState } from "../types/visitor-card";

async function jsonOf<T>(response: Response): Promise<T> {
  const data = (await response.json()) as T & { error?: string };
  if (!response.ok) throw new Error(data.error ?? "请求失败");
  return data;
}

export async function getMyVisitorCard(): Promise<MyVisitorCardState> {
  return jsonOf<MyVisitorCardState>(
    await fetch("/api/v1/auth/visitor-card", { credentials: "same-origin" }),
  );
}

export async function generateMyVisitorCard(): Promise<MyVisitorCardState> {
  return jsonOf<MyVisitorCardState>(
    await fetch("/api/v1/auth/visitor-card/generate", {
      method: "POST",
      credentials: "same-origin",
    }),
  );
}

export function myVisitorCardFileUrl(
  format: "png" | "pdf",
  download = false,
  cacheBust?: string | number,
): string {
  const params = new URLSearchParams({ format });
  if (download) params.set("download", "1");
  if (cacheBust !== undefined) params.set("v", String(cacheBust));
  return `/api/v1/auth/visitor-card/file?${params.toString()}`;
}
