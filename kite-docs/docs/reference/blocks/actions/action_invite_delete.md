---
sidebar_position: 26.15
---

import EmbedFlowNode from "../../../../src/components/EmbedFlowNode";
import NodeInfoExplorer from "../../../../src/components/NodeInfoExplorer";

# Delete invite

<EmbedFlowNode type="action_invite_delete" />

The `Delete invite` block deletes an invite link, so nobody can join with it anymore. The bot needs the `Manage Channels` permission.

Set `Invite Code` to the code, like `abc123`, or paste the whole link, like `https://discord.gg/abc123`. To delete an invite the flow made, use `{{ result('invite').code }}` from its [Create invite](./action_invite_create.md) block.

<NodeInfoExplorer type="action_invite_delete" />
