import { Link } from "react-router";
import { PageHeading } from "@/components/PageHeading";
import { Button } from "@/components/ui/button";

export function NotFoundPage() {
  return (
    <main className="mx-auto max-w-xl p-6 py-20">
      <PageHeading title="Page not found" className="text-2xl font-bold">Page not found</PageHeading>
      <p className="mt-3 text-muted-foreground">There is nothing at this address. The link may be old or mistyped.</p>
      <Button asChild className="mt-6">
        <Link to="/">See all lessons</Link>
      </Button>
    </main>
  );
}
