import { createDefaultPreset } from "ts-jest";

const tsJestTransformCfg = createDefaultPreset({
  tsconfig: {
    esModuleInterop: true,
    jsx: "react-jsx",
    resolveJsonModule: true,
  },
}).transform;

/** @type {import("jest").Config} **/
export default {
  testEnvironment: "jsdom",
  setupFilesAfterEnv: ["<rootDir>/src/test-setup.ts"],
  testMatch: ['<rootDir>/src/**/test.*.ts', '<rootDir>/src/**/test.*.tsx'],
  moduleNameMapper: {
    "\\.(css|scss)$": "<rootDir>/src/test-style-mock.ts",
    // marked only exports an ESM build; its UMD bundle loads under CommonJS Jest.
    "^marked$": "<rootDir>/node_modules/marked/lib/marked.umd.js",
  },
  transform: {
    ...tsJestTransformCfg,
  },
};
