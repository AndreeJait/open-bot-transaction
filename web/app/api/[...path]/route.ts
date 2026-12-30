// The browser talks only to this app; /api/v1/* goes on to the Go API. The
// address is read at run time, so one image works everywhere.
const target = process.env.API_URL ?? "http://localhost:8080";
const pass = ["accept", "content-type", "content-length", "cookie", "origin", "sec-fetch-site", "x-forwarded-for", "user-agent", "x-language"];

async function forward(req: Request, { params }: { params: Promise<{ path: string[] }> }) {
  const { path } = await params;
  const problem = (status: number, message: string) => Response.json({ error: { code: "proxy", message } }, { status });
  if (path[0] !== "v1") return problem(404, "Not found");
  const url = `${target}/${path.map(encodeURIComponent).join("/")}${new URL(req.url).search}`;
  const headers = new Headers();
  for (const name of pass) {
    const value = req.headers.get(name);
    if (value) headers.set(name, value);
  }
  try {
    const body = req.method === "GET" || req.method === "HEAD" ? undefined : req.body;
    const res = await fetch(url, { method: req.method, headers, body, redirect: "manual", cache: "no-store", duplex: "half" } as RequestInit);
    const out = new Headers();
    for (const name of ["content-type", "content-disposition", "cache-control", "set-cookie"]) {
      const value = res.headers.get(name);
      if (value) out.set(name, value);
    }
    return new Response(res.body, { status: res.status, headers: out });
  } catch (err) {
    console.error("api proxy:", err);
    return problem(502, "Server SlipLedger tidak bisa dihubungi. Coba lagi sebentar lagi.");
  }
}

export { forward as GET, forward as POST, forward as PUT, forward as DELETE };
export const dynamic = "force-dynamic";
