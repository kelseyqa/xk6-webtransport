// Allow any HTTPS URL import (such as jslib.k6.io modules)
declare module "https://*" {
  const mod: Record<string, unknown>;
  export default mod;
  export function textSummary(
    data: unknown,
    options?: {
      indent?: string;
      enableColors?: boolean;
      summaryTimeUnit?: string;
      summaryTrendStats?: string[];
    },
  ): string;
}

// Optional fallback for other k6 extension modules if needed
declare module "k6/x/*" {
  const ext: Record<string, unknown>;
  export default ext;
}
