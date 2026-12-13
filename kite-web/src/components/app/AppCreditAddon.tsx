import { useState } from "react";
import { MinusIcon, PlusIcon } from "lucide-react";
import {
  useAppSubscriptions,
  useBillingCreditAddon,
  useBillingPlans,
} from "@/lib/hooks/api";
import { useSubscriptionCreditAddon } from "@/lib/hooks/billing";
import { formatMoney, formatPrice } from "@/lib/billing";
import { formatDate, formatNumber } from "@/lib/utils";
import {
  BillingCreditAddon,
  BillingPlan,
  Subscription,
} from "@/lib/types/wire.gen";
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "../ui/card";
import { Button } from "../ui/button";
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "../ui/alert-dialog";

// AppCreditAddon lets the owner of a subscription to a plan with extra
// credits add them on top of the plan's.
export default function AppCreditAddon() {
  const subscriptions = useAppSubscriptions();
  const plans = useBillingPlans();
  const addon = useBillingCreditAddon();

  const subscription = subscriptions?.find(
    (s) => s!.active && addon?.plan_ids.includes(s!.plan_id)
  );
  const plan = plans?.find((p) => p!.id === subscription?.plan_id);

  if (!addon || !subscription || !plan) return null;

  return (
    <CreditAddonCard
      // Starts over from the saved quantity once it changes.
      key={subscription.credit_addon_quantity}
      addon={addon}
      subscription={subscription}
      plan={plan}
    />
  );
}

function CreditAddonCard({
  addon,
  subscription,
  plan,
}: {
  addon: BillingCreditAddon;
  subscription: Subscription;
  plan: BillingPlan;
}) {
  const yearly = subscription.interval === "yearly";
  const unitPrice = yearly ? addon.yearly_price : addon.price;
  const per = yearly ? "year" : "month";

  const [quantity, setQuantity] = useState(subscription.credit_addon_quantity);

  const blocker = !subscription.manageable
    ? "Only whoever pays for this plan can add extra credits."
    : subscription.source !== "paddle"
    ? "Click Move to Paddle below first. Then you can add extra credits."
    : !unitPrice
    ? "Extra credits are only available on monthly plans for now."
    : null;

  return (
    <Card className="mt-16">
      <CardHeader>
        <CardTitle className="text-xl mb-1">Extra credits</CardTitle>
        <CardDescription>
          Add credits on top of the{" "}
          {formatNumber(plan.feature_usage_credits_per_month)} that come with
          Kite {plan.title}. Each {formatNumber(addon.credits)} extra costs $
          {formatPrice(unitPrice)} a {per}, and you can change them any time.
        </CardDescription>
      </CardHeader>
      <CardContent>
        {blocker ? (
          <p className="text-sm text-muted-foreground">{blocker}</p>
        ) : (
          <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:gap-6">
            <div className="flex items-center gap-3">
              <Button
                variant="outline"
                size="icon"
                aria-label="Fewer extra credits"
                disabled={quantity <= 0}
                onClick={() => setQuantity(quantity - 1)}
              >
                <MinusIcon className="h-4 w-4" />
              </Button>
              <div className="min-w-32 text-center">
                <div className="text-xl font-semibold tabular-nums">
                  {formatNumber(quantity * addon.credits)}
                </div>
                <div className="text-xs text-muted-foreground">
                  extra credits a month
                </div>
              </div>
              <Button
                variant="outline"
                size="icon"
                aria-label="More extra credits"
                disabled={quantity >= addon.max_quantity}
                onClick={() => setQuantity(quantity + 1)}
              >
                <PlusIcon className="h-4 w-4" />
              </Button>
            </div>
            <p className="text-sm text-muted-foreground">
              Your app gets{" "}
              {formatNumber(
                plan.feature_usage_credits_per_month + quantity * addon.credits
              )}{" "}
              credits a month
              {quantity > 0
                ? `, and you pay $${formatPrice(
                    quantity * unitPrice
                  )} a ${per} for the extra credits.`
                : "."}
              {quantity >= addon.max_quantity &&
                ` That's the most you can add.`}
            </p>
          </div>
        )}
      </CardContent>
      {!blocker && (
        <CardFooter>
          <CreditAddonButton
            subscription={subscription}
            addon={addon}
            quantity={quantity}
            per={per}
          />
        </CardFooter>
      )}
    </Card>
  );
}

function CreditAddonButton({
  subscription,
  addon,
  quantity,
  per,
}: {
  subscription: Subscription;
  addon: BillingCreditAddon;
  quantity: number;
  per: string;
}) {
  const [open, setOpen] = useState(false);
  const { update, updating, preview, previewing, previewResult } =
    useSubscriptionCreditAddon(subscription.id);

  const current = subscription.credit_addon_quantity;
  const fewer = quantity < current;

  function openDialog() {
    preview(quantity);
    setOpen(true);
  }

  const nextPayment = subscription.renews_at
    ? ` on ${formatDate(new Date(subscription.renews_at))}`
    : "";

  let description: string;
  if (previewing || !previewResult) {
    description = "Checking what this costs...";
  } else if (!previewResult.success) {
    description = previewResult.error.message;
  } else {
    // In the currency the customer pays in, which can differ from the
    // dollar prices on the card.
    const { action, amount, recurring_amount, currency_code } =
      previewResult.data;
    const money = formatMoney(amount, currency_code);
    const after = `From your next payment${nextPayment}, you pay ${formatMoney(
      recurring_amount,
      currency_code
    )} a ${per}.`;
    description =
      action === "charge"
        ? `You pay ${money} now for the rest of this billing period. The credits apply right away. ${after}`
        : action === "credit"
        ? `You get ${money} back as credit toward your next payments. ${after}`
        : `Nothing is charged now. ${after}`;
    if (fewer) {
      description +=
        " Your app has fewer credits right away. If it already used more than that this month, it pauses until the month ends.";
    }
  }

  return (
    <>
      <Button disabled={quantity === current || updating} onClick={openDialog}>
        {current === 0 ? "Add extra credits" : "Change extra credits"}
      </Button>
      <AlertDialog open={open} onOpenChange={setOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>
              {quantity === 0
                ? "Remove your extra credits?"
                : `${current === 0 ? "Add" : "Change to"} ${formatNumber(
                    quantity * addon.credits
                  )} extra credits a month?`}
            </AlertDialogTitle>
            <AlertDialogDescription>{description}</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <Button
              disabled={previewing || !previewResult?.success || updating}
              onClick={() => update(quantity, () => setOpen(false))}
            >
              {quantity === 0
                ? "Remove extra credits"
                : current === 0
                ? "Add extra credits"
                : "Change extra credits"}
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
