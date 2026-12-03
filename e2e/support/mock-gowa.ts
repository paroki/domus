import http from "node:http";
import type { AddressInfo } from "node:net";

let server: http.Server | null = null;
let baseUrl = "";

export async function startMockGowaServer(): Promise<string> {
  if (server && baseUrl) return baseUrl;

  return await new Promise<string>((resolve, reject) => {
    const srv = http.createServer((req, res) => {
      if (req.method === "POST" && req.url === "/send/message") {
        req.resume();
        req.on("end", () => {
          res.writeHead(200, { "Content-Type": "application/json" });
          res.end(JSON.stringify({ code: "SUCCESS" }));
        });
        return;
      }
      res.writeHead(404);
      res.end();
    });

    srv.once("error", reject);
    srv.listen(0, "127.0.0.1", () => {
      server = srv;
      const addr = srv.address() as AddressInfo | null;
      if (!addr) {
        reject(new Error("Mock GOWA server failed to bind"));
        return;
      }
      baseUrl = `http://127.0.0.1:${addr.port}`;
      resolve(baseUrl);
    });
  });
}

export async function stopMockGowaServer(): Promise<void> {
  const srv = server;
  server = null;
  baseUrl = "";
  if (!srv) return;
  await new Promise<void>((resolve) => srv.close(() => resolve()));
}
