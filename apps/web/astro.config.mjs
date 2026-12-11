// @ts-check
import { defineConfig } from "astro/config";
import tailwindcss from "@tailwindcss/vite";

// Absolute URLs for canonical and social tags. Vercel sets the second variable.
const vercelHost = process.env.VERCEL_PROJECT_PRODUCTION_URL;

export default defineConfig({
  site: process.env.SITE_URL ?? (vercelHost ? `https://${vercelHost}` : undefined),
  vite: {
    plugins: [tailwindcss()],
  },
});
