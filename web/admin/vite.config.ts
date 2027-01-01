import { sentryVitePlugin } from "@sentry/vite-plugin";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import path from "path";
import { defineConfig } from "vite";

export default defineConfig(({ command }) => ({
  base: command === "serve" ? "/admin/" : "./",
  build: {
    minify: true,
    sourcemap: true,
    cssCodeSplit: true,
  },
  resolve: {
    alias: {
      "@": path.resolve(__dirname, "src"),
    },
  },
  server: {
    proxy: {
      "/admin/api": "http://127.0.0.1:8090",
    },
  },
  plugins: [
    {
      name: "admin-login-callback",
      configureServer(server) {
        server.middlewares.use((request, response, next) => {
          if (request.url === "/admin" || request.url?.startsWith("/admin?")) {
            response.writeHead(302, {
              Location: request.url.replace("/admin", "/admin/"),
            });
            response.end();
            return;
          }
          next();
        });
      },
    },
    svelte(),
    sentryVitePlugin({
      org: "climblive",
      project: "app",
      authToken: process.env.SENTRY_AUTH_TOKEN,
    }),
  ],
}));
