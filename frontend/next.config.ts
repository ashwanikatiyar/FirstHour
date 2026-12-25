import path from "node:path";
import type { NextConfig } from "next";

const config: NextConfig = {
  // Plain files, so the site needs no server of its own.
  output: "export",
  trailingSlash: true,
  reactStrictMode: true,
  poweredByHeader: false,
  turbopack: { root: path.resolve(import.meta.dirname) },
};

export default config;
