import { NodeId, ThumbnailNode } from "@/lib/message/document";
import { ThumbnailSize } from "@/lib/message/schema";
import { useDocumentStoreApi, useNode } from "@/lib/message/state";
import { nodeField } from "@/lib/message/validationStore";
import MessageComponentCard from "./MessageComponentCard";
import MessageComponentMediaFields from "./MessageComponentMediaFields";
import MessageInput from "./MessageInput";

/** Only ever a section accessory, which holds a single node. */
export default function MessageComponentThumbnail({ id }: { id: NodeId }) {
  const data = useNode<ThumbnailNode>(id);
  const { update } = useDocumentStoreApi().getState();

  if (!data) return null;

  return (
    <MessageComponentCard id={id} label="Thumbnail" numbered={false}>
      <MessageComponentMediaFields id={id} />
      <MessageInput
        type="select"
        label="Size"
        value={(data.size ?? 0).toString()}
        options={[
          { label: "Large, smaller on narrow screens", value: "0" },
          { label: "Large", value: "1" },
          { label: "Medium, smaller on narrow screens", value: "2" },
          { label: "Medium", value: "3" },
          { label: "Small", value: "4" },
        ]}
        placeholder="Select size"
        onChange={(v) => {
          const size = parseInt(v, 10) as ThumbnailSize;
          update<ThumbnailNode>(id, { size: size || undefined });
        }}
        validation={nodeField<ThumbnailNode>(id, "size")}
      />
    </MessageComponentCard>
  );
}
