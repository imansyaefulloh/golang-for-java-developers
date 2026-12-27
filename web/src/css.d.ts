import "react";

declare module "react" {
  interface CSSProperties {
    /** The color of the language that a part of the page is about. */
    "--language"?: string;
  }
}
