import { getBackendBaseUrl } from "@/lib/backend";

export async function POST(request: Request) {
  const backendResponse = await fetch(`${getBackendBaseUrl()}/api/v1/auth/register`, {
    method: "POST",
    headers: {
      "content-type": request.headers.get("content-type") ?? "application/json",
    },
    body: await request.text(),
    cache: "no-store",
  });

  const responseText = await backendResponse.text();
  return new Response(responseText, {
    status: backendResponse.status,
    headers: {
      "content-type": backendResponse.headers.get("content-type") ?? "application/json",
      "set-cookie": backendResponse.headers.get("set-cookie") ?? "",
    },
  });
}