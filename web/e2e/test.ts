import { test as base } from "@playwright/test";

export { expect, type Page } from "@playwright/test";

/**
 * Docker replaces runners all the time, which adds and removes network cards on
 * this computer. Chrome notices, and drops requests that it is just opening
 * (ERR_NETWORK_CHANGED). So the page's own files are fetched outside of Chrome.
 * Requests to the api, such as runs, are not touched.
 */
export const test = base.extend({
  context: async ({ context }, provide) => {
    await context.route(
      (url) => !url.pathname.startsWith("/api/"),
      async (route) => {
        try {
          await route.fulfill({ response: await route.fetch() });
        } catch {
          await route.abort().catch(() => {}); // The page was closed meanwhile.
        }
      },
    );
    await provide(context);
  },
});
