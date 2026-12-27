import { useEffect, useRef, type ReactNode } from "react";
import { useLocation } from "react-router";

const SITE = "Golang for Java Developers";

/**
 * The page's h1. It also names the browser tab, and gets the focus after a link
 * was followed, so screen readers announce the new page.
 */
export function PageHeading({ title, className, children }: { title?: string; className?: string; children: ReactNode }) {
  const heading = useRef<HTMLHeadingElement>(null);
  const isFirstPage = useLocation().key === "default";

  useEffect(() => {
    document.title = title ? `${title} · ${SITE}` : SITE;
  }, [title]);

  useEffect(() => {
    if (!isFirstPage) heading.current?.focus();
  }, [isFirstPage, title]);

  return (
    <h1 ref={heading} tabIndex={-1} className={`outline-none ${className ?? ""}`}>
      {children}
    </h1>
  );
}
