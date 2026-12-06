---
sidebar_position: 17.5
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

Settings you leave empty keep what the server already has, so you only need to fill in what should change. At least one setting has to be filled in. The block can't remove a channel that's already set, like the AFK channel, and it doesn't change the icon or banner.

Anyone who can use a command with this block can change your server through your bot, so limit who can use it with [command permissions](/reference/command).

The result is the edited server, so later blocks can use e.g. `{{ result('guild').name }}`.

<NodeInfoExplorer type="action_guild_edit" />
