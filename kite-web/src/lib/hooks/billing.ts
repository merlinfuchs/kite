import { useCallback } from "react";
import {
  CheckoutEventNames,
  initializePaddle,
  Paddle,
} from "@paddle/paddle-js";
import {
  useAppSubscriptionCreditAddonPreviewMutation,
  useAppSubscriptionCreditAddonUpdateMutation,
  useAppSubscriptionManageMutation,
  useAppSubscriptionMoveMutation,
  useAppSubscriptionPlanUpdateMutation,
  useCheckoutCreateMutation,
  useCreditPackCheckoutMutation,
  useSubscriptionMoveLinkMutation,
} from "../api/mutations";
import { useAppId } from "./params";
import { toast } from "sonner";
import { AnalyticsEvent, track } from "../analytics";
import {
  BillingCheckoutResponse,
  BillingPlan,
  Subscription,
} from "../types/wire.gen";
import { BillingInterval } from "../billing";

// useCheckout opens the checkout of the plan, of Lemon Squeezy or Paddle,
// whichever the service sells new subscriptions through.
export function useCheckout() {
  const appId = useAppId();
  const checkoutMutation = useCheckoutCreateMutation(appId);

  return useCallback(
    (plan: BillingPlan, interval: BillingInterval) => {
      const properties = { plan: plan.id, interval };

      checkoutMutation.mutate(
        { plan_id: plan.id, interval },
        {
          onSuccess(res) {
            if (!res.success) {
              toast.error(
                `Failed to create checkout: ${res.error.message} ${res.error.code}`
              );
              return;
            }

            track("checkout_started", properties);
            if (res.data.provider === "paddle") {
              openPaddleCheckout(res.data, properties);
            } else {
              openLemonSqueezyCheckout(res.data.url!, properties);
            }
          },
        }
      );
    },
    [checkoutMutation]
  );
}

export function useCreditPackCheckout() {
  const appId = useAppId();
  const checkoutMutation = useCreditPackCheckoutMutation(appId);

  const buy = useCallback(
    (quantity: number) => {
      checkoutMutation.mutate(
        { quantity },
        {
          onSuccess(res) {
            if (!res.success) {
              toast.error(
                `Failed to create credit checkout: ${res.error.message} ${res.error.code}`
              );
              return;
            }

            track("checkout_started", {
              product: "monthly_credits",
              quantity: quantity.toString(),
            });
            if (res.data.provider === "paddle") {
              openPaddleCheckout(res.data, {
                product: "monthly_credits",
                quantity: quantity.toString(),
              });
            } else {
              toast.error(
                "Monthly credit subscriptions require Paddle checkout."
              );
            }
          },
        }
      );
    },
    [checkoutMutation]
  );

  return { buy, isPending: checkoutMutation.isPending };
}

function openLemonSqueezyCheckout(
  url: string,
  properties: Record<string, string>
) {
  const lemonSqueezy = (window as any).LemonSqueezy;
  // Lemon.js has no event for closing the checkout, so abandoned checkouts
  // are the started ones that never complete.
  lemonSqueezy.Setup({
    eventHandler: (event: { event: string }) => {
      if (event.event === "Checkout.Success") {
        track("checkout_completed", properties);
      }
    },
  });
  lemonSqueezy.Url.Open(url);
}

let paddle: Promise<Paddle | undefined> | undefined;
// The open checkout, for the events of Paddle.js, which
// are set up once for all checkouts.
let paddleCheckout:
  | { completedEvent: AnalyticsEvent; properties: Record<string, string> }
  | undefined;

// loadPaddle loads Paddle.js the first time a checkout opens, so pages without
// one don't load it.
function loadPaddle(token: string, sandbox: boolean) {
  paddle ??= initializePaddle({
    token,
    environment: sandbox ? "sandbox" : "production",
    eventCallback(event) {
      if (
        event.name === CheckoutEventNames.CHECKOUT_COMPLETED &&
        paddleCheckout
      ) {
        track(paddleCheckout.completedEvent, paddleCheckout.properties);
      }
    },
  }).catch((err) => {
    // Retried with the next checkout, like after an ad blocker is turned off.
    paddle = undefined;
    throw err;
  });
  return paddle;
}

async function openPaddleCheckout(
  checkout: BillingCheckoutResponse,
  properties: Record<string, string>,
  completedEvent: AnalyticsEvent = "checkout_completed"
) {
  try {
    const instance = await loadPaddle(
      checkout.paddle_client_token!,
      !!checkout.paddle_sandbox
    );
    if (!instance) throw new Error("Paddle.js isn't available");

    paddleCheckout = { completedEvent, properties };
    instance.Checkout.open({
      transactionId: checkout.paddle_transaction_id!,
      customer: checkout.customer_email
        ? { email: checkout.customer_email }
        : undefined,
      settings: { successUrl: checkout.success_url },
    });
  } catch {
    toast.error(
      "The checkout couldn't open. Check that nothing blocks paddle.com and try again."
    );
  }
}

function startMoveCheckout(
  checkout: BillingCheckoutResponse,
  properties: Record<string, string>
) {
  track("subscription_move_started", properties);
  openPaddleCheckout(checkout, properties, "subscription_moved");
}

// useSubscriptionMove opens the checkout that moves a Lemon Squeezy
// subscription to Paddle. It costs nothing, and the service keeps the plan and
// the date of the next payment once it's done.
export function useSubscriptionMove(subscription: Subscription) {
  const appId = useAppId();
  const moveMutation = useAppSubscriptionMoveMutation(appId, subscription.id);

  const move = useCallback(() => {
    moveMutation.mutate(undefined, {
      onSuccess(res) {
        if (!res.success) {
          toast.error(
            `Failed to move subscription: ${res.error.message} ${res.error.code}`
          );
          return;
        }

        startMoveCheckout(res.data, {
          plan: subscription.plan_id,
          interval: subscription.interval,
        });
      },
    });
  }, [moveMutation, subscription.plan_id, subscription.interval]);

  return { move, isPending: moveMutation.isPending };
}

// useSubscriptionMoveLink opens the same checkout as useSubscriptionMove from
// the token of a link sent to the owner, without logging in. It returns the
// error of a link that doesn't work anymore, to show on the page.
export function useSubscriptionMoveLink(token: string) {
  const moveMutation = useSubscriptionMoveLinkMutation();
  const res = moveMutation.data;

  const move = useCallback(() => {
    moveMutation.mutate(
      { token },
      {
        onSuccess(res) {
          if (res.success) startMoveCheckout(res.data, { source: "link" });
        },
      }
    );
  }, [moveMutation, token]);

  return {
    move,
    isPending: moveMutation.isPending,
    error: res && !res.success ? res.error : undefined,
  };
}

// useSubscriptionPlanSwitch moves an existing subscription onto another plan.
// The returned callback is a no-op without a subscription to switch, so callers
// can hold the hook unconditionally.
export function useSubscriptionPlanSwitch(subscriptionId: string | undefined) {
  const appId = useAppId();
  const planUpdateMutation = useAppSubscriptionPlanUpdateMutation(
    appId,
    subscriptionId ?? ""
  );

  return useCallback(
    (plan: BillingPlan, interval: BillingInterval) => {
      if (!subscriptionId) return;

      planUpdateMutation.mutate(
        { plan_id: plan.id, interval },
        {
          onSuccess(res) {
            if (res.success) {
              track("plan_switched", { plan: plan.id, interval });
              toast.success("Your plan has been updated.");
            } else {
              toast.error(
                `Failed to switch plan: ${res.error.message} ${res.error.code}`
              );
            }
          },
        }
      );
    },
    [planUpdateMutation, subscriptionId]
  );
}

// useSubscriptionCreditAddon changes the extra credits of a subscription, and
// previews what a change costs right away.
export function useSubscriptionCreditAddon(subscriptionId: string) {
  const appId = useAppId();
  const updateMutation = useAppSubscriptionCreditAddonUpdateMutation(
    appId,
    subscriptionId
  );
  const previewMutation = useAppSubscriptionCreditAddonPreviewMutation(
    appId,
    subscriptionId
  );

  const update = useCallback(
    (quantity: number, onDone?: () => void) => {
      updateMutation.mutate(
        { quantity },
        {
          onSuccess(res) {
            if (res.success) {
              track("credit_addon_changed", { quantity });
              toast.success("Your extra credits have been updated.");
              onDone?.();
            } else {
              toast.error(
                `Failed to change extra credits: ${res.error.message} ${res.error.code}`
              );
            }
          },
        }
      );
    },
    [updateMutation]
  );

  const { mutate: previewMutate } = previewMutation;
  const preview = useCallback(
    (quantity: number) => previewMutate({ quantity }),
    [previewMutate]
  );

  return {
    update,
    updating: updateMutation.isPending,
    preview,
    previewing: previewMutation.isPending,
    previewResult: previewMutation.data,
  };
}

export function useSubscriptionCustomerPortal(subscriptionId: string) {
  const manageMutation = useAppSubscriptionManageMutation(subscriptionId);

  return useCallback(() => {
    manageMutation.mutate(undefined, {
      onSuccess(res) {
        if (res.success) {
          window.location.href = res.data.customer_portal_url;
        } else {
          toast.error(
            `Failed to manage subscription: ${res.error.message} ${res.error.code}`
          );
        }
      },
    });
  }, [manageMutation]);
}

export function useSubscriptionUpdatePaymentMethod(subscription: Subscription) {
  const manageMutation = useAppSubscriptionManageMutation(subscription.id);
  const source = subscription.source;

  return useCallback(() => {
    manageMutation.mutate(undefined, {
      onSuccess(res) {
        if (!res.success) {
          toast.error(
            `Failed to manage subscription: ${res.error.message} ${res.error.code}`
          );
        } else if (source === "paddle") {
          // A page of Paddle's customer portal, not an overlay.
          window.location.href = res.data.update_payment_method_url;
        } else {
          (window as any).LemonSqueezy.Url.Open(
            res.data.update_payment_method_url
          );
        }
      },
    });
  }, [manageMutation, source]);
}
