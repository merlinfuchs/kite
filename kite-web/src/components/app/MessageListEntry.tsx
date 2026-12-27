import {
  CheckIcon,
  CopyPlusIcon,
  EllipsisIcon,
  MailIcon,
  Share2Icon,
  Trash2Icon,
} from "lucide-react";
import {
  Card,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "../ui/card";
import { Button } from "../ui/button";
import { useRouter } from "next/router";
import Link from "next/link";
import { Message } from "@/lib/types/wire.gen";
import ConfirmDialog from "../common/ConfirmDialog";
import BundleInstallBadge from "./BundleInstallBadge";
import { useAppId } from "@/lib/hooks/params";
import { toast } from "sonner";
import { useMessageDeleteMutation } from "@/lib/api/mutations";
import { formatDateTime } from "@/lib/utils";
import { DropdownMenuItem } from "../ui/dropdown-menu";
import {
  DropdownMenu,
  DropdownMenuGroup,
  DropdownMenuContent,
  DropdownMenuTrigger,
} from "../ui/dropdown-menu";
import MessageDuplicateDialog from "./MessageDuplicateDialog";
import FlowExportDialog from "./FlowExportDialog";
import { messageToShared } from "@/lib/flow/messageTemplates";
import { useMoveToFolder } from "./ItemFolders";
import { Checkbox } from "../ui/checkbox";

export default function MessageListEntry({
  message,
  selected = false,
  onSelectedChange,
}: {
  message: Message;
  selected?: boolean;
  onSelectedChange?: (selected: boolean) => void;
}) {
  const router = useRouter();

  const deleteMutation = useMessageDeleteMutation(useAppId(), message.id);
  const folder = useMoveToFolder(message);

  function remove() {
    deleteMutation.mutate(undefined, {
      onSuccess(res) {
        if (res.success) {
          toast.success("Message template deleted.");
        } else {
          toast.error(
            `Failed to delete message template: ${res.error.message} (${res.error.code})`
          );
        }
      },
    });
  }

  return (
    <Card className="relative">
      <div className="px-6 pt-4 sm:absolute sm:top-0 sm:right-0 sm:pt-3 sm:pr-4">
        <div className="flex items-center space-x-2">
          <CheckIcon className="h-5 w-5 text-green-500" />
          <div className="text-sm text-muted-foreground">
            {formatDateTime(new Date(message.updated_at))}
          </div>
        </div>
      </div>
      <CardHeader className="pt-3 sm:pt-6 sm:pr-48">
        <CardTitle className="text-base flex flex-wrap items-center gap-x-2 gap-y-1">
          <div className="flex items-center gap-2 min-w-0">
            <MailIcon className="h-5 w-5 flex-none text-muted-foreground" />
            <div className="min-w-0 break-words">{message.name}</div>
          </div>
          <BundleInstallBadge bundleInstallId={message.bundle_install_id} />
        </CardTitle>
        <CardDescription className="text-sm">
          {message.description}
        </CardDescription>
      </CardHeader>
      <CardFooter className="flex space-x-3">
        <Button size="sm" variant="outline" asChild>
          <Link
            href={{
              pathname: "/apps/[appId]/messages/[messageId]",
              query: {
                appId: router.query.appId,
                messageId: message.id,
              },
            }}
          >
            Manage
          </Link>
        </Button>
        {onSelectedChange && (
          <Checkbox
            checked={selected}
            onCheckedChange={(checked) => onSelectedChange(checked === true)}
            aria-label={`Select ${message.name}`}
            className="rounded-[35%]"
          />
        )}
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button size="icon" variant="ghost">
              <EllipsisIcon className="h-5 w-5 text-muted-foreground" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent>
            <DropdownMenuGroup>
              <ConfirmDialog
                title="Are you sure that you want to delete this message?"
                description="This will remove the message from your app and cannot be undone."
                onConfirm={remove}
              >
                <DropdownMenuItem onSelect={(e) => e.preventDefault()}>
                  <Trash2Icon className="h-4 w-4 mr-2 text-muted-foreground" />
                  Delete message
                </DropdownMenuItem>
              </ConfirmDialog>
              <MessageDuplicateDialog message={message}>
                <DropdownMenuItem onSelect={(e) => e.preventDefault()}>
                  <CopyPlusIcon className="h-4 w-4 mr-2 text-muted-foreground" />
                  Duplicate message
                </DropdownMenuItem>
              </MessageDuplicateDialog>
              <FlowExportDialog
                title="Export message template"
                type="message"
                shareData={{ message: messageToShared(message) }}
                flows={Object.values(message.flow_sources ?? {})}
                excludeMessageIds={[message.id]}
              >
                <DropdownMenuItem onSelect={(e) => e.preventDefault()}>
                  <Share2Icon className="h-4 w-4 mr-2 text-muted-foreground" />
                  Export message
                </DropdownMenuItem>
              </FlowExportDialog>
              {folder.menu}
            </DropdownMenuGroup>
          </DropdownMenuContent>
        </DropdownMenu>
        {folder.dialog}
      </CardFooter>
    </Card>
  );
}
