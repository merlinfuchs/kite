import { ReactNode } from "react";

// PageMessage is the heading and text of a page outside of an app that only
// says what happened, like a link that doesn't work.
export default function PageMessage({
  title,
  children,
}: {
  title: string;
  children: ReactNode;
}) {
  return (
    <div>
      <h1 className="text-lg font-semibold md:text-2xl mb-1">{title}</h1>
      <p className="text-muted-foreground text-sm">{children}</p>
    </div>
  );
}
