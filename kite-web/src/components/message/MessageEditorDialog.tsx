import MessageEditor from "@/components/message/MessageEditor";
import MessageEditorPreview from "@/components/message/MessageEditorPreview";
import MessagePreviewDrawer from "@/components/message/MessagePreviewDrawer";
import { ScrollArea } from "@/components/ui/scroll-area";
import { useMessageUpdateMutation } from "@/lib/api/mutations";
import { useMessageQuery } from "@/lib/api/queries";
import { useResponseData } from "@/lib/hooks/api";
import { useAppId } from "@/lib/hooks/params";
import { parseMessageData } from "@/lib/message/schemaRestore";
import {
  CurrentMessageStoreProvider,
  getMessage,
  useCurrentFlowStore,
  useDocumentStoreApi,
} from "@/lib/message/state";
import {
  ComponentProps,
  ReactNode,
  useCallback,
  useEffect,
  useRef,
} from "react";
import { toast } from "sonner";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogTitle,
  DialogTrigger,
} from "../ui/dialog";
import { MessageData } from "@/lib/types/message.gen";

function MessageEditorDialogInner({
  children,
  message,
  onClose,
  editsMessage,
}: {
  children: ReactNode;
  message: MessageData;
  // changed is whether the user changed the message since it was opened.
  onClose: (message: MessageData, changed: boolean) => void;
  // The message replaces one that was already sent.
  editsMessage?: boolean;
}) {
  const ignoreChange = useRef(false);

  const messageStore = useDocumentStoreApi();
  const flowStore = useCurrentFlowStore();

  useEffect(() => {
    try {
      const data = parseMessageData(message);

      ignoreChange.current = true;
      messageStore.getState().replaceAll(data);
      messageStore.temporal.getState().clear();
      ignoreChange.current = false;
    } catch (e) {
      toast.error(`Failed to parse message data: ${e}`);
    }
  }, [message, messageStore, flowStore]);

  const onOpenChange = useCallback(
    (open: boolean) => {
      if (open || !message) return;

      const changed = messageStore.temporal.getState().pastStates.length > 0;
      onClose(getMessage(messageStore), changed);
    },
    [message, onClose, messageStore]
  );

  return (
    <Dialog onOpenChange={onOpenChange}>
      <DialogTrigger asChild>{children}</DialogTrigger>
      <DialogContent className="h-full max-h-none rounded-none sm:h-[90dvh] sm:rounded-lg w-full md:max-w-[90dvw] xl:max-w-7xl p-0 !animate-none">
        <DialogTitle className="hidden">Message editor</DialogTitle>
        <DialogDescription className="hidden">
          Edit your message.
        </DialogDescription>

        <div className="flex min-h-full w-full flex-col">
          <div className="h-full w-full flex flex-col">
            {message && (
              <>
                <div className="flex flex-auto overflow-y-hidden flex-col xl:flex-row h-full">
                  <ScrollArea className="flex flex-col xl:w-7/12 pt-3 pb-24 xl:pb-8 space-y-8 h-full px-3 md:px-5 lg:px-10">
                    {/* Flows can't upload files, so messages sent from them can't have any. */}
                    <MessageEditor
                      disableFlowEditor
                      disableAttachments
                      editsMessage={editsMessage}
                    />
                  </ScrollArea>
                  <div className="hidden xl:block py-5 w-5/12 h-full pr-5">
                    <MessageEditorPreview className="rounded-lg" />
                  </div>
                </div>

                <MessagePreviewDrawer />
              </>
            )}
          </div>
        </div>
      </DialogContent>
    </Dialog>
  );
}

export default function MessageEditorDialog({
  disableInteractive,
  ...props
}: ComponentProps<typeof MessageEditorDialogInner> & {
  // For messages without flows, whose buttons and select menus would do
  // nothing.
  disableInteractive?: boolean;
}) {
  return (
    <CurrentMessageStoreProvider noInteractive={disableInteractive}>
      <MessageEditorDialogInner {...props} />
    </CurrentMessageStoreProvider>
  );
}
