---
sidebar_position: 27.1
---

import EmbedFlowNode from "../../../../src/components/EmbedFlowNode";
import NodeInfoExplorer from "../../../../src/components/NodeInfoExplorer";

# Edit server

<EmbedFlowNode type="action_guild_edit" />

The `Edit server` block changes the settings of the server the flow runs in, or of another server by its ID. The bot needs the `Manage Server` permission.

You can change:

- Name and description
- Verification level, default notifications, and explicit content filter
- AFK channel and AFK timeout
- System messages channel
- Rules channel, community updates channel, and language of community servers
- Boost progress bar

Fill in only what should change, at least one setting. Settings you leave empty stay as they are. The block can't remove a channel that's already set, like the AFK channel. It doesn't change the server icon or banner either.

Anyone who can use a command with this block can change your server through your bot, so limit who can use it with [command permissions](/reference/command).

Later blocks can use the edited server, like `{{ result('guild').name }}`.

<NodeInfoExplorer type="action_guild_edit" />
