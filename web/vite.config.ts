import { createHmac } from "node:crypto";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import { defineConfig, type Plugin } from "vite";

const repoRoot = resolve(import.meta.dirname, "..");

export default defineConfig({
  plugins: [svelte(), devInitDataPlugin()],
  build: {
    outDir: resolve(repoRoot, "internal/webui/dist"),
    emptyOutDir: true,
  },
  server: {
    port: 5173,
    proxy: {
      "/v1": "http://127.0.0.1:8080",
      "/health": "http://127.0.0.1:8080",
    },
  },
});

function devInitDataPlugin(): Plugin {
  return {
    name: "finbot-dev-init-data",
    apply: "serve",
    configureServer(server) {
      server.middlewares.use("/__dev/init-data", (_req, res) => {
        try {
          const initData = signDevInitData();
          res.statusCode = 200;
          res.setHeader("Content-Type", "application/json");
          res.end(JSON.stringify({ initData }));
        } catch (err) {
          res.statusCode = 500;
          res.setHeader("Content-Type", "application/json");
          res.end(JSON.stringify({ error: err instanceof Error ? err.message : "mock initData failed" }));
        }
      });
    },
  };
}

function signDevInitData(): string {
  const token = botToken();
  if (token === "") {
    throw new Error("BOT_TOKEN is required for local mock initData");
  }
  const userID = process.env.WEBAPP_DEV_USER_ID?.trim() || "1";
  const user = JSON.stringify({ id: Number(userID), username: "dev" });
  const authDate = String(Math.floor(Date.now() / 1000));
  const queryID = "DEV";
  const pairs = [
    ["auth_date", authDate],
    ["query_id", queryID],
    ["user", user],
  ].sort(([a], [b]) => a.localeCompare(b));
  const check = pairs.map(([key, value]) => `${key}=${value}`).join("\n");
  const secret = createHmac("sha256", "WebAppData").update(token).digest();
  const hash = createHmac("sha256", secret).update(check).digest("hex");
  const params = new URLSearchParams();
  params.set("auth_date", authDate);
  params.set("query_id", queryID);
  params.set("user", user);
  params.set("hash", hash);
  return params.toString();
}

function botToken(): string {
  const fromEnv = process.env.BOT_TOKEN?.trim() ?? "";
  if (fromEnv !== "") {
    return fromEnv;
  }
  try {
    const raw = readFileSync(resolve(repoRoot, ".env"), "utf8");
    for (const line of raw.split("\n")) {
      const trimmed = line.trim();
      if (trimmed === "" || trimmed.startsWith("#")) {
        continue;
      }
      const eq = trimmed.indexOf("=");
      if (eq <= 0) {
        continue;
      }
      if (trimmed.slice(0, eq) === "BOT_TOKEN") {
        return trimmed.slice(eq + 1).trim();
      }
    }
  } catch {
    return "";
  }
  return "";
}
