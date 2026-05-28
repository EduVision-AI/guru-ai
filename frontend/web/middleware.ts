import { NextResponse } from "next/server";
import type { NextRequest } from "next/server";

export function middleware(request: NextRequest) {
  // Example: redirect /dashboard to /login if no cookie set (minimal safe default)
  const url = request.nextUrl.clone();
  if (url.pathname.startsWith("/dashboard") && !request.cookies.get("__session")) {
    url.pathname = "/login";
    return NextResponse.redirect(url);
  }
  return NextResponse.next();
}

export const config = {
  matcher: ["/dashboard/:path*"],
};
