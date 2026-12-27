import { Moon, Sun } from "lucide-react";
import { Button } from "@/components/ui/button";
import { switchTheme, useTheme } from "./useTheme";

/** Shows the theme that it switches to. */
export function ThemeButton() {
  const isDark = useTheme() === "dark";
  const label = isDark ? "Switch to the light theme" : "Switch to the dark theme";
  return (
    <Button variant="ghost" size="icon-sm" aria-label={label} title={label} onClick={switchTheme}>
      {isDark ? <Sun aria-hidden /> : <Moon aria-hidden />}
    </Button>
  );
}
