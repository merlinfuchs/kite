import { useState } from "react";
import { MinusIcon, PlusIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { useCreditPackCheckout } from "@/lib/hooks/billing";
import { useBillingCreditPack } from "@/lib/hooks/api";
import { formatPrice } from "@/lib/billing";
import { formatNumber } from "@/lib/utils";
import { Subscription } from "@/lib/types/wire.gen";

export default function AppCreditPack({
  subscription,
}: {
  subscription?: Subscription;
}) {
  const pack = useBillingCreditPack();
  const [quantity, setQuantity] = useState(1);
  const { buy, isPending } = useCreditPackCheckout();

  if (!pack || !pack.enabled) return null;

  const totalCredits = quantity * pack.credits;
  const totalPrice = quantity * pack.price;
  const activeSubscription = subscription?.active;

  return (
    <Card className="mt-8">
      <CardHeader>
        <CardTitle className="text-xl mb-1">
          Monthly credits
        </CardTitle>
        <CardDescription>
          {activeSubscription
            ? "This app has an active monthly credit subscription. It renews each month until canceled."
            : "Subscribe on any plan, including the free plan."}{" "}
          Each pack adds {formatNumber(pack.credits)} credits to this app&apos;s
          monthly limit.
        </CardDescription>
      </CardHeader>
      {activeSubscription ? (
        <CardContent>
          <p className="text-sm text-muted-foreground">
            Manage or cancel this subscription under Subscription history below.
          </p>
        </CardContent>
      ) : (
        <>
          <CardContent>
            <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:gap-6">
              <div className="flex items-center gap-3">
                <Button
                  variant="outline"
                  size="icon"
                  aria-label="Fewer credit packs"
                  disabled={quantity <= 1 || isPending}
                  onClick={() => setQuantity(quantity - 1)}
                >
                  <MinusIcon className="h-4 w-4" />
                </Button>
                <div className="min-w-32 text-center">
                  <div className="text-xl font-semibold tabular-nums">
                    {formatNumber(totalCredits)}
                  </div>
                  <div className="text-xs text-muted-foreground">credits</div>
                </div>
                <Button
                  variant="outline"
                  size="icon"
                  aria-label="More credit packs"
                  disabled={quantity >= pack.max_quantity || isPending}
                  onClick={() => setQuantity(quantity + 1)}
                >
                  <PlusIcon className="h-4 w-4" />
                </Button>
              </div>
              <p className="text-sm text-muted-foreground">
                {quantity} {quantity === 1 ? "pack" : "packs"} - $
                {formatPrice(totalPrice)} a month
              </p>
            </div>
          </CardContent>
          <CardFooter>
            <Button
              disabled={isPending}
              onClick={() => buy(quantity)}
            >
              {isPending
                ? "Opening checkout..."
                : `Subscribe to ${formatNumber(totalCredits)} monthly credits`}
            </Button>
          </CardFooter>
        </>
      )}
    </Card>
  );
}
