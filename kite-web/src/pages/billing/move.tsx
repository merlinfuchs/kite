import BaseLayout from "@/components/common/BaseLayout";
import PageMessage from "@/components/common/PageMessage";
import AccountPageLayout from "@/components/app/AccountPageLayout";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { loginUrl } from "@/lib/api/client";
import { useSubscriptionMoveLink } from "@/lib/hooks/billing";
import { useRouter } from "next/router";
import { ReactNode } from "react";

// The page of the link in the DM that asks owners who pay through Lemon
// Squeezy to move to Paddle. The link's token opens the checkout of the move
// without logging in, and Paddle sends them back here with moved set.
export default function SubscriptionMovePage() {
  const router = useRouter();
  const token =
    typeof router.query.token === "string" ? router.query.token : "";
  const moved = router.query.moved === "true";

  return (
    <BaseLayout title="Move your subscription to Paddle" noindex>
      <AccountPageLayout showAccount={false}>
        {!router.isReady ? (
          <Skeleton className="h-40" />
        ) : moved ? (
          <PageMessage title="Your subscription is moved">
            Paddle bills it from your next payment on, and your plan stays the
            same. We cancel the Lemon Squeezy subscription for you, so you
            don&apos;t pay twice.
          </PageMessage>
        ) : !token ? (
          <LoginMessage title="This link doesn't work">
            Open the button in the message from your bot again, or log in and
            click Move to Paddle on the Plans page of your app.
          </LoginMessage>
        ) : (
          <MoveForm token={token} />
        )}
      </AccountPageLayout>
    </BaseLayout>
  );
}

function MoveForm({ token }: { token: string }) {
  const { move, isPending, error } = useSubscriptionMoveLink(token);

  if (error) {
    return (
      <LoginMessage title="This link doesn't work">
        {error.message}. Log in and open the Plans page of your app to see your
        subscription. If it can still move, Move to Paddle is there.
      </LoginMessage>
    );
  }

  return (
    <div className="space-y-5">
      <PageMessage title="Move your subscription to Paddle">
        Lemon Squeezy, which bills your Kite subscription, shuts down on March
        31, 2027. Move it to Paddle to keep your plan after that. You pay
        nothing today, and your next payment stays on the same date. If Lemon
        Squeezy couldn&apos;t charge your last payment, you pay for your plan at
        checkout instead, and it renews from that day on. We cancel the Lemon
        Squeezy subscription for you.
      </PageMessage>
      <Button onClick={move} disabled={isPending}>
        Move to Paddle
      </Button>
    </div>
  );
}

function LoginMessage({
  title,
  children,
}: {
  title: string;
  children: ReactNode;
}) {
  return (
    <div className="space-y-5">
      <PageMessage title={title}>{children}</PageMessage>
      <Button asChild variant="outline">
        <a href={loginUrl}>Log in with Discord</a>
      </Button>
    </div>
  );
}
