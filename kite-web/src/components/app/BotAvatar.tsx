import kiteAvatar from "@/assets/logo/avatar@1024.png";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { useApp } from "@/lib/hooks/api";
import { App } from "@/lib/types/wire.gen";
import { BotIcon } from "lucide-react";

// BotAvatar is the avatar of the app's bot, which the service stores so it's
// known while the bot isn't running. Apps on the Kite bot show its avatar.
//
// It shows the app from the current route unless an app is given, which is
// how lists of apps show each app's own bot.
export default function BotAvatar({
  app,
  className,
  fallbackClassName,
}: {
  app?: App;
  className?: string;
  fallbackClassName?: string;
}) {
  const routeApp = useApp();
  const shown = app ?? routeApp;
  const avatarUrl =
    shown?.bot_type === "shared" ? kiteAvatar.src : shown?.avatar_url;

  return (
    <Avatar className={className}>
      {avatarUrl && <AvatarImage src={avatarUrl} alt="" />}
      <AvatarFallback className={fallbackClassName}>
        <BotIcon className="size-5" />
      </AvatarFallback>
    </Avatar>
  );
}
