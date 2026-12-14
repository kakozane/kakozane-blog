import { api } from "../../../shared/api/server.server";
import type { MyVisitorCardState } from "../types/visitor-card";

export async function myVisitorCard(request: Request): Promise<MyVisitorCardState | null> {
  const response = await fetch(`${api}/api/v1/auth/visitor-card`, {
    headers: { Cookie: request.headers.get("Cookie") ?? "" },
  }).catch(() => null);
  if (!response?.ok) return null;
  return (await response.json()) as MyVisitorCardState;
}
