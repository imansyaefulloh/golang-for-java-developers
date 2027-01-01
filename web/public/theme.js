// Runs before anything is drawn, so the page never flashes in other colors.
// Later changes are made by useTheme.ts and useScheme.ts in src/features/theme/.
{
  let theme;
  let scheme;
  try {
    theme = JSON.parse(localStorage.getItem("gfj:theme"));
  } catch {
    // Storage is blocked or damaged, so the system decides.
  }
  try {
    scheme = JSON.parse(localStorage.getItem("gfj:scheme"));
  } catch {
    // The default colors, for the same reason.
  }
  if (theme !== "light" && theme !== "dark") {
    theme = matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
  }
  document.documentElement.dataset.theme = theme;
  document.documentElement.dataset.scheme = typeof scheme === "string" ? scheme : "default"; // Without colors for it, the default ones apply.
}
