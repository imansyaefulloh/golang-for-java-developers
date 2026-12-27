import { Component, type ReactNode } from "react";
import { Button } from "@/components/ui/button";

/** Shown when a page can't be loaded, for example without a connection. */
export class ErrorBoundary extends Component<{ children: ReactNode }, { failed: boolean }> {
  override state = { failed: false };

  static getDerivedStateFromError() {
    return { failed: true };
  }

  override render() {
    if (!this.state.failed) return this.props.children;
    return (
      <main className="mx-auto max-w-xl p-6 py-20">
        <h1 className="text-2xl font-bold">This page couldn't be loaded</h1>
        <p className="mt-3 text-muted-foreground">Check your connection, then try again.</p>
        <Button className="mt-6" onClick={() => window.location.reload()}>
          Reload the page
        </Button>
      </main>
    );
  }
}
