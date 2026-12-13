import AppLayout from "@/components/app/AppLayout";
import { getAppShellLayout } from "@/components/app/AppShell";
import { Separator } from "@/components/ui/separator";
import env from "@/lib/env/client";
import AppSubscriptionList from "@/components/app/AppSubscriptionList";
import AppPricingList from "@/components/app/AppPricingList";
import AppCreditAddon from "@/components/app/AppCreditAddon";

const breadcrumbs = [
  {
    label: "Plans",
  },
];

export default function AppPremiumPage() {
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

      <AppSubscriptionList />
    </AppLayout>
  );
}

AppPremiumPage.getLayout = getAppShellLayout;
