import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import env from "@/lib/env/client";
import { cn } from "@/lib/utils";
import { FormEvent, useId, useState } from "react";

// On kite.onl, the newsletter runs on merlinfuchs.com, which sends the
// confirmation email and allows requests from kite.onl.
const subscribeUrl = env.NEXT_PUBLIC_NEWSLETTER_URL;

export const newsletterEnabled = !!subscribeUrl;

type Status = "idle" | "submitting" | "success" | "invalid" | "error";

const statusMessages: Partial<Record<Status, string>> = {
  success: "Almost done. Check your inbox and click the link to confirm.",
  invalid: "That doesn't look like an email address. Check it and try again.",
  error: "Couldn't sign you up right now. Try again in a minute.",
};

// The text says who sends the emails and what about, which the signup counts
// as consent to. Keep its meaning when changing it.
export default function NewsletterForm({
  compact,
  className,
}: {
  compact?: boolean;
  className?: string;
}) {
  const id = useId();
  const [status, setStatus] = useState<Status>("idle");

  async function onSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    const data = new FormData(form);

    setStatus("submitting");
    try {
      const res = await fetch(subscribeUrl!, {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({
          email: data.get("email"),
          // Only bots fill in this hidden field.
          website: data.get("website") ?? "",
        }),
      });
      if (res.ok) {
        setStatus("success");
        form.reset();
      } else {
        setStatus(res.status === 400 ? "invalid" : "error");
      }
    } catch {
      setStatus("error");
    }
  }

  return (
    <div
      className={cn(
        compact && "flex flex-col md:flex-row md:items-start gap-x-8 gap-y-4",
        className
      )}
    >
      <div className={cn(compact && "md:flex-1")}>
        <p className={cn("text-muted-foreground", compact && "text-sm")}>
          I&apos;m Merlin, the developer of Kite. Sign up to get my emails
          about Kite and the other things I build. I only send one when I have
          something worth sharing.
        </p>
        {compact && (
          <p className="text-sm text-muted-foreground mt-1">
            You can unsubscribe at any time.
          </p>
        )}
      </div>

      <div className={cn(compact ? "md:w-96" : "mt-4")}>
        <form onSubmit={onSubmit} className="flex gap-2 relative">
          <label htmlFor={`${id}-email`} className="sr-only">
            Email address
          </label>
          <Input
            id={`${id}-email`}
            name="email"
            type="email"
            required
            autoComplete="email"
            placeholder="you@example.com"
            className={cn(!compact && "max-w-sm")}
          />
          <input
            type="text"
            name="website"
            tabIndex={-1}
            autoComplete="off"
            aria-hidden="true"
            className="absolute -left-[10000px] w-px h-px opacity-0"
          />
          <Button type="submit" disabled={status === "submitting"}>
            Subscribe
          </Button>
        </form>
        <p
          role="status"
          className={cn(
            "text-sm mt-2 empty:mt-0",
            status === "success" ? "text-foreground" : "text-destructive"
          )}
        >
          {statusMessages[status]}
        </p>
        {!compact && (
          <p className="text-sm text-muted-foreground mt-2">
            You can unsubscribe at any time.
          </p>
        )}
      </div>
    </div>
  );
}
