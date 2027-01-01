import { Button } from "../ui/button";
import AppEmptyPlaceholder from "./AppEmptyPlaceholder";
import { Skeleton } from "../ui/skeleton";
import AutoAnimate from "../common/AutoAnimate";
import { useMessages } from "@/lib/hooks/api";
import MessageListEntry from "./MessageListEntry";
import MessageCreateDialog from "./MessageCreateDialog";
import { MailPlusIcon } from "lucide-react";
import FlowImportDialog from "./FlowImportDialog";
import SearchableList, { ListActions } from "./SearchableList";
import {
  FolderActions,
  FolderItemsProvider,
  useItemGroupOf,
} from "./ItemFolders";
import { useAppId } from "@/lib/hooks/params";
import { PlanLimitCount, PlanLimitGate, usePlanLimit } from "./PlanLimit";
import { useState } from "react";
import { useMessagesBulkDeleteMutation } from "@/lib/api/mutations";
import BulkItemActions from "./BulkItemActions";
import { toast } from "sonner";

export default function MessageList() {
  const messages = useMessages();
  const availableMessages =
    messages?.filter(
      (message): message is NonNullable<typeof message> => !!message
    ) ?? [];
  const limit = usePlanLimit("max_messages", messages?.length);
  const appId = useAppId();
  const groupOf = useItemGroupOf();
  const [selectedIds, setSelectedIds] = useState<string[]>([]);
  const bulkDelete = useMessagesBulkDeleteMutation(appId);

  const messageActions = (
    <PlanLimitGate limit={limit} noun="message templates" from="messages">
      <MessageCreateDialog>
        <Button>Create message</Button>
      </MessageCreateDialog>
      <FlowImportDialog kind="message">
        <Button variant="outline">Import message</Button>
      </FlowImportDialog>
    </PlanLimitGate>
  );

  return (
    <AutoAnimate className="flex flex-col md:flex-1 space-y-5">
      {!messages ? (
        <>
          <Skeleton className="h-28" />
          <Skeleton className="h-28" />
          <Skeleton className="h-28" />
        </>
      ) : messages.length === 0 ? (
        <AppEmptyPlaceholder
          icon={MailPlusIcon}
          title="No message templates yet"
          description="Design a message once and send it from any of your commands and events."
          action={<ListActions>{messageActions}</ListActions>}
        />
      ) : (
        <FolderItemsProvider
          kind="messages"
          items={messages}
          selectedIds={selectedIds}
          setSelectedIds={setSelectedIds}
        >
          <BulkItemActions
            allIds={availableMessages.map((message) => message.id)}
            selectedIds={selectedIds.filter((id) =>
              availableMessages.some((message) => message.id === id)
            )}
            setSelectedIds={setSelectedIds}
            noun="message template"
            folderKind="messages"
            busy={bulkDelete.isPending}
            onDelete={() =>
              bulkDelete.mutate(selectedIds, {
                onSuccess: (results) => {
                  const failed = results.filter((result) => !result.success);
                  if (failed.length)
                    toast.error(
                      `Failed to delete message templates: ${failed[0].error.message}`
                    );
                  else {
                    toast.success(
                      `${selectedIds.length} message templates deleted.`
                    );
                    setSelectedIds([]);
                  }
                },
                onError: (error) =>
                  toast.error(
                    `Failed to delete message templates: ${error.message}`
                  ),
              })
            }
          />
          <SearchableList
            items={messages}
            fields={(message) => [message.name, message.description]}
            renderItem={(message) => (
              <MessageListEntry
                message={message}
                selected={selectedIds.includes(message.id)}
                onSelectedChange={(checked) =>
                  setSelectedIds((ids) =>
                    checked
                      ? [...new Set([...ids, message.id])]
                      : ids.filter((id) => id !== message.id)
                  )
                }
                key={message.id}
              />
            )}
            placeholder="Search message templates"
            actions={messageActions}
            status={
              <PlanLimitCount
                limit={limit}
                noun="message templates"
                from="messages"
              />
            }
            groups={{
              list: `${appId}:messages`,
              of: groupOf,
              actions: (group) => <FolderActions group={group} />,
            }}
          />
        </FolderItemsProvider>
      )}
    </AutoAnimate>
  );
}
