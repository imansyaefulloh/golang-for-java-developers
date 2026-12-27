// Runs before anything is drawn, so the page never flashes in the other theme.
// Later changes are made by src/features/theme/useTheme.ts.
{
  let theme;
  try {
    theme = JSON.parse(localStorage.getItem("gfj:theme"));
  } catch {
    // Storage is blocked or damaged, so the system decides.
  }
  if (theme !== "light" && theme !== "dark") {
    theme = matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
  }
  document.documentElement.dataset.theme = theme;
}
