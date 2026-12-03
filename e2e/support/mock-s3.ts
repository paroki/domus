import http from "node:http";
import type { AddressInfo } from "node:net";

let server: http.Server | null = null;
let baseUrl = "";
const objects = new Map<string, Buffer>();

export async function startMockS3Server(): Promise<string> {
  if (server && baseUrl) return baseUrl;

  return await new Promise<string>((resolve, reject) => {
    const srv = http.createServer((req, res) => {
      const key = req.url ?? "/";
      if (req.method === "PUT") {
        const chunks: Buffer[] = [];
        req.on("data", (c: Buffer) => chunks.push(c));
        req.on("end", () => {
          objects.set(key, Buffer.concat(chunks));
          res.writeHead(200);
          res.end();
        });
        return;
      }
      if (req.method === "GET") {
        const data = objects.get(key);
        if (!data) {
          res.writeHead(404);
          res.end();
          return;
        }
        res.writeHead(200, { "Content-Type": "application/octet-stream" });
        res.end(data);
        return;
      }
      if (req.method === "DELETE") {
        objects.delete(key);
        res.writeHead(204);
        res.end();
        return;
      }
      res.writeHead(405);
      res.end();
    });

    srv.once("error", reject);
    srv.listen(0, "127.0.0.1", () => {
      server = srv;
      const addr = srv.address() as AddressInfo | null;
      if (!addr) {
        reject(new Error("Mock S3 server failed to bind"));
        return;
      }
      baseUrl = `http://127.0.0.1:${addr.port}`;
      resolve(baseUrl);
    });
  });
}

export async function stopMockS3Server(): Promise<void> {
  const srv = server;
  server = null;
  baseUrl = "";
  objects.clear();
  if (!srv) return;
  await new Promise<void>((resolve) => srv.close(() => resolve()));
}
