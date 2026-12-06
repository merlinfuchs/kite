import AppLayout from "@/components/app/AppLayout";
import { getAppShellLayout } from "@/components/app/AppShell";
import { Separator } from "@/components/ui/separator";
import env from "@/lib/env/client";
import AppSubscriptionList from "@/components/app/AppSubscriptionList";
import AppPricingList from "@/components/app/AppPricingList";
import AppCreditAddon from "@/components/app/AppCreditAddon";
import AppCreditPack from "@/components/app/AppCreditPack";
import { useAppSubscriptions } from "@/lib/hooks/api";

const breadcrumbs = [
  {
    label: "Plans",
  },
];

export default function AppPremiumPage() {
  const creditSubscription = useAppSubscriptions()?.find(
    (subscription) => subscription?.credit_pack && subscription.active
  );

  return (
    <AppLayout title="Plans" breadcrumbs={breadcrumbs}>
      <div>
        <h1 className="text-lg font-semibold md:text-2xl mb-1">Plans</h1>
        <p className="text-muted-foreground text-sm">
          Pick a plan for your app and manage its subscription.{" "}
          <a
            href={`${env.NEXT_PUBLIC_DOCS_LINK}/reference/premium`}
            target="_blank"
            className="text-primary hover:underline"
          >
            Learn more
          </a>
        </p>
      </div>
      <Separator className="my-8 xl:mb-20" />

      <AppPricingList />

      <AppCreditAddon />
      <AppCreditPack subscription={creditSubscription} />

      <AppSubscriptionList />
    </AppLayout>
  );
}

AppPremiumPage.getLayout = getAppShellLayout;
