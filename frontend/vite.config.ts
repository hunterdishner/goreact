import { defineConfig, loadEnv } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, "..", "");
  const isProd = mode === "production";
  const uiPort = parseInt(process.env.UI_PORT || env.UI_PORT || "5000", 10);
  const apiPort = parseInt(process.env.APP_PORT || env.APP_PORT || "9000", 10);
  const apiTarget = `http://127.0.0.1:${apiPort}`;
  const explicitBase =
    process.env.VITE_APP_BASE_URL ||
    process.env.APP_BASE_URL ||
    env.VITE_APP_BASE_URL ||
    env.APP_BASE_URL;
  const appBaseUrl =
    explicitBase ?? (isProd ? "" : `http://127.0.0.1:${apiPort}`);

  return {
    envDir: "..",
    define: {
      "import.meta.env.VITE_APP_BASE_URL": JSON.stringify(appBaseUrl),
    },
    plugins: [react(), tailwindcss()],
    server: {
      host: "127.0.0.1",
      port: uiPort,
      strictPort: true,
      proxy: {
        "/api": {
          target: apiTarget,
          changeOrigin: true,
        },
        "/auth": {
          target: apiTarget,
          changeOrigin: true,
        },
        "/stripe": {
          target: apiTarget,
          changeOrigin: true,
        },
      },
    },
  };
});
