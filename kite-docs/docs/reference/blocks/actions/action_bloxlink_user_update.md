---
sidebar_position: 37.052
---

import EmbedFlowNode from "../../../../src/components/EmbedFlowNode";
import NodeInfoExplorer from "../../../../src/components/NodeInfoExplorer";

# Update Bloxlink user

<EmbedFlowNode type="action_bloxlink_user_update" />

The `Update Bloxlink user` block asks the [Bloxlink](https://blox.link) bot to update a member, the same as if they ran `/verify` in your server. Bloxlink gives and takes roles and sets their nickname by the binds and settings of your server in the Bloxlink dashboard. Use it after a member is ranked in your Roblox group, so their Discord roles match their new rank right away.

Bloxlink makes the changes right after the block runs and doesn't tell Kite what it changed, so the block has no result. Bloxlink's own log channel shows the roles it gave and took.

The Bloxlink bot has to be in your server with the `Manage Roles` and `Manage Nicknames` permissions. If Bloxlink can't find or update the member, the block fails. An [Error handler](../controls/control_error_handler.md) block can catch it.

It needs the [Bloxlink integration](../../integrations.md), enabled with your server's API key from the Bloxlink dashboard. Bloxlink's server keys only work for their own server, so the block updates the member in the server the flow runs in, unless you set another server ID. Test runs don't send the update.

<NodeInfoExplorer type="action_bloxlink_user_update" />
