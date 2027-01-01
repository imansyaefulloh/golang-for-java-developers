import { Link, NavLink } from "react-router";
import { Logo } from "@/components/Logo";
import { Button } from "@/components/ui/button";
import { SchemeMenu } from "@/features/theme/SchemeMenu";
import { ThemeButton } from "@/features/theme/ThemeButton";
import { courses } from "./courses";

/** The top of the home page and of the course pages. */
export function SiteHeader() {
  return (
    <header className="flex items-center gap-2 py-4 text-sm">
      <div className="min-w-0 flex-1">
        <Link to="/" className="inline-flex items-center gap-2.5 rounded-sm py-1 font-semibold">
          <Logo />
          Golang for Java Developers
        </Link>
      </div>
      <nav aria-label="Courses" className="flex gap-1 max-md:hidden">
        {courses.map(({ path, shortName }) => (
          <Button key={path} asChild variant="ghost" size="sm" className="text-muted-foreground aria-[current]:bg-accent aria-[current]:text-foreground">
            <NavLink to={path}>{shortName}</NavLink>
          </Button>
        ))}
      </nav>
      <SchemeMenu />
      <ThemeButton />
    </header>
  );
}
