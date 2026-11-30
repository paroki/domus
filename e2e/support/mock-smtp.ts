import { createServer, type Server, type Socket } from "node:net";

let smtpServer: Server | null = null;

function handleConnection(socket: Socket): void {
  let buffer = "";
  let inData = false;

  socket.write("220 localhost ESMTP\r\n");

  socket.on("data", (chunk: Buffer) => {
    buffer += chunk.toString("utf8");

    while (true) {
      const idx = buffer.indexOf("\n");
      if (idx === -1) break;

      const rawLine = buffer.slice(0, idx + 1);
      buffer = buffer.slice(idx + 1);
      const line = rawLine.replace(/\r?\n$/, "");

      if (inData) {
        if (line === ".") {
          inData = false;
          socket.write("250 Queued\r\n");
        }
        continue;
      }

      const upper = line.toUpperCase();
      if (
        upper.startsWith("EHLO ") ||
        upper.startsWith("HELO ") ||
        upper === "EHLO" ||
        upper === "HELO" ||
        upper.startsWith("MAIL FROM:") ||
        upper.startsWith("RCPT TO:")
      ) {
        socket.write("250 OK\r\n");
      } else if (upper === "DATA") {
        inData = true;
        socket.write("354 End\r\n");
      } else if (upper === "QUIT") {
        socket.write("221 Bye\r\n");
        socket.end();
        return;
      } else {
        socket.write("500 Unknown\r\n");
      }
    }
  });
}

export async function startMockSMTPServer(): Promise<number> {
  if (smtpServer) {
    const addr = smtpServer.address();
    if (addr && typeof addr === "object") {
      return addr.port;
    }
  }

  return await new Promise<number>((resolve, reject) => {
    const srv = createServer(handleConnection);
    srv.once("error", reject);
    srv.listen(0, "127.0.0.1", () => {
      smtpServer = srv;
      const addr = srv.address();
      if (!addr || typeof addr === "string") {
        reject(new Error("Mock SMTP server failed to bind to TCP port"));
        return;
      }
      resolve(addr.port);
    });
  });
}

export async function stopMockSMTPServer(): Promise<void> {
  const srv = smtpServer;
  smtpServer = null;
  if (!srv) return;
  await new Promise<void>((resolve) => {
    srv.close(() => resolve());
  });
}
