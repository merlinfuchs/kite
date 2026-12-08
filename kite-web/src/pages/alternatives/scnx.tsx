import ComparisonPage, {
  ComparisonPageContent,
} from "@/components/landing/ComparisonPage";
import {
  aiBuilderPoint,
  freeFaq,
  noCodeFaq,
  openSourcePoint,
} from "@/components/landing/copy";

const content: ComparisonPageContent = {
  title: "Free SCNX alternative",
  description:
    "Looking for an SCNX alternative? Kite is a free, open source Discord bot maker. One bot can join up to 100 servers, with no ad check-ins and a free custom status.",
  competitor: "SCNX",
  lastChecked: "December 2026",
  heading: "A free SCNX alternative",
  intro:
    "On Kite's free plan, one bot can join up to 100 servers, and you never watch an ad to keep it online. A free SCNX bot works on 1 server and needs an ad every 14 days. Both give you your own Discord bot without code. SCNX is built around ready-made modules, and its visual editor for custom commands is in beta.",
  chooseKite: [
    "Your bot should work on more than one server",
    "You need more than 10 custom commands without paying",
    "You don't want to watch ads to keep your bot online",
    "You want to remove all branding from your bot without paying",
  ],
  chooseCompetitor: [
    "You want dozens of ready-made modules, like social media notifications",
    "You'd rather turn on modules than build commands",
    "You want a ticket and modmail support bot and are fine with paying",
  ],
  rows: [
    {
      feature: "Servers per bot",
      kite: "100 free, more on paid plans",
      competitor: "1, extra servers cost extra on paid plans",
    },
    {
      feature: "Custom commands (free)",
      kite: "15",
      competitor: "10 triggers",
    },
    {
      feature: "Keeping your bot online (free)",
      kite: "Always online",
      competitor: "Watch an ad every 14 days",
    },
    {
      feature: "Branding on your bot (free)",
      kite: 'Default "Powered by Kite.onl" status, free to change',
      competitor: '"Powered by scnx.xyz" in embeds',
    },
    {
      feature: "Custom status (free)",
      kite: "Yes",
      competitor: "Yes",
    },
    {
      feature: "Ready-made modules",
      kite: "100+ templates, including leveling and economy",
      competitor: "Many",
    },
    {
      feature: "Open source",
      kite: "Yes",
      competitor: "Bot core is source-available",
    },
  ],
  reasons: [
    {
      title: "One bot for many servers",
      description:
        "An SCNX bot only works on the server it was made for, even on paid plans, where each extra server costs extra. A Kite bot can join up to 100 servers on the free plan.",
    },
    {
      title: "No ad check-ins",
      description:
        "To keep a free SCNX bot online, someone on your team watches a short ad every 14 days. Kite keeps your bot online without any check-ins.",
    },
    {
      title: "Remove branding for free",
      description:
        'SCNX adds "Powered by scnx.xyz" to your bot\'s embeds, and removing all SCNX branding needs the Professional plan. Kite only shows "Powered by Kite.onl" as your bot\'s status until you set your own, which is free.',
    },
    aiBuilderPoint,
    openSourcePoint,
  ],
  faqs: [freeFaq, noCodeFaq],
};

export default function ScnxAlternativePage() {
  return <ComparisonPage content={content} />;
}
