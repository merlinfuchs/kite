import MessageAttachmentSection from "./MessageAttachmentSection";
import MessageEmbedSection from "./MessageEmbedSection";
import MessageBody from "./MessageBody";
import MessageOptions from "./MessageOptions";
import MessageControls from "./MessageControls";
import MessageValidator from "./MessageValidator";
import MessageComponentsSection from "./MessageComponentsSection";
import MessageComponentsV2Toggle from "./MessageComponentsV2Toggle";
import { useComponentsV2Enabled } from "@/lib/message/state";

export default function MessageEditor({
  disableFlowEditor,
  disableAttachments,
  editsMessage,
}: {
  disableFlowEditor?: boolean;
  disableAttachments?: boolean;
  // The message replaces one that was already sent.
  editsMessage?: boolean;
}) {
  // Components v2 messages can't have content or embeds, the components replace both.
  const componentsV2 = useComponentsV2Enabled();

  return (
    <div className="space-y-8">
      <MessageControls />
      <div className="flex flex-wrap items-center justify-between gap-3">
        <MessageComponentsV2Toggle />
        <MessageOptions editsMessage={editsMessage} />
      </div>
      {!componentsV2 && <MessageBody />}

      {!disableAttachments && <MessageAttachmentSection />}
      {!componentsV2 && <MessageEmbedSection />}
      <MessageComponentsSection disableFlowEditor={disableFlowEditor} />

      <MessageValidator />
    </div>
  );
}
