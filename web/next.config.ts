import type { NextConfig } from "next";
export default {
  experimental: { goRoutes: true },
  allowedDevOrigins: ["127.0.0.1"],
} satisfies NextConfig;
