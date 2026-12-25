import next from "eslint-config-next/core-web-vitals";
import typescript from "eslint-config-next/typescript";

const config = [
  { ignores: [".next/**", "out/**", "public/**", "next-env.d.ts", "test-results/**", "playwright-report/**"] },
  ...next,
  ...typescript,
  {
    rules: {
      "no-console": "error", // use lib/logger, so nothing private is printed by accident
      "@typescript-eslint/no-explicit-any": "error",
    },
  },
];

export default config;
