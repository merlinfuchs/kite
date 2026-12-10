import HomeCTASection from "@/components/home/HomeCTASection";
import HomeFooter from "@/components/home/HomeFooter";
import HomeLayout from "@/components/home/HomeLayout";
import NewsletterForm, {
  newsletterEnabled,
} from "@/components/home/NewsletterForm";
import Link from "next/link";
import NotFoundPage from "./404";

export default function NewsletterPage() {
  if (!newsletterEnabled) {
    return <NotFoundPage />;
  }

  return (
    <HomeLayout
      title="Newsletter: Kite updates by email"
      description="Updates by email from Merlin, the developer of Kite, the free Discord bot maker, about Kite and the new things he builds."
    >
      <section className="container max-w-3xl py-16 md:py-24">
        <h1 className="text-4xl md:text-5xl font-bold">
          Kite updates by email
        </h1>

        <div className="mt-10 rounded-lg border bg-muted/30 p-6">
          <NewsletterForm />
        </div>

        <p className="text-muted-foreground mt-8">
          New blocks, templates, and plan changes are also on the{" "}
          <Link href="/changelog" className="text-primary hover:underline">
            changelog
          </Link>
          .
        </p>
      </section>

      <HomeCTASection />
      <HomeFooter newsletter={false} />
    </HomeLayout>
  );
}
