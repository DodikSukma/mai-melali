import { NextRequest, NextResponse } from "next/server"

export function middleware(request: NextRequest) {
  const token = request.cookies.get("mai_access")?.value
  const role  = request.cookies.get("mai_role")?.value
  const { pathname } = request.nextUrl

  const isDashboard = pathname.startsWith("/dashboard")
  const isAuthPage  = pathname === "/login" || pathname === "/register"

  // Unauthenticated user trying to reach a protected route → login
  if (isDashboard && !token) {
    const url = request.nextUrl.clone()
    url.pathname = "/login"
    url.searchParams.set("next", pathname)
    return NextResponse.redirect(url)
  }

  // Already authenticated user hitting login/register → correct dashboard
  if (isAuthPage && token) {
    const url = request.nextUrl.clone()
    url.pathname = role === "business_owner" ? "/dashboard/business" : "/dashboard/guide"
    return NextResponse.redirect(url)
  }

  return NextResponse.next()
}

export const config = {
  matcher: ["/dashboard/:path*", "/login", "/register"],
}
