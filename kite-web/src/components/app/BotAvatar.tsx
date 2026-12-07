import kiteAvatar from "@/assets/logo/avatar@1024.png";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { useApp } from "@/lib/hooks/api";
import { BotIcon } from "lucide-react";

// BotAvatar is the avatar of the app's bot, which the service stores so it's
// known while the bot isn't running. Apps on the Kite bot show its avatar.
export default function BotAvatar({
  className,
  fallbackClassName,
}: {
  className?: string;
  fallbackClassName?: string;
}) {
  const app = useApp();
  const avatarUrl =
    app?.bot_type === "shared" ? kiteAvatar.src : app?.avatar_url;

  return (
    <Avatar className={className}>
      {avatarUrl && <AvatarImage src={avatarUrl} alt="" />}
      <AvatarFallback className={fallbackClassName}>
        <BotIcon className="size-5" />
      </AvatarFallback>
    </Avatar>
  );
}
