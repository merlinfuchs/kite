---
sidebar_position: 37.052
---

import EmbedFlowNode from "../../../../src/components/EmbedFlowNode";
import NodeInfoExplorer from "../../../../src/components/NodeInfoExplorer";

# Update Bloxlink user

<EmbedFlowNode type="action_bloxlink_user_update" />

The `Update Bloxlink user` block asks the [Bloxlink](https://blox.link) bot to update a member, the same as if they ran `/verify` in your server. Bloxlink gives and takes roles and sets their nickname by the binds and settings of your server in the Bloxlink dashboard. Use it after a member is ranked in your Roblox group, so their Discord roles match their new rank right away.

The result has `added_roles` and `removed_roles` with the names of the roles Bloxlink gave and took, and `nickname`, the member's new nickname, which is empty if Bloxlink didn't set one.

The Bloxlink bot has to be in your server and needs the permissions to manage the roles and nicknames. If Bloxlink can't find the member, the block fails, so connect its error output to handle it.

It needs the [Bloxlink integration](../../integrations.md), enabled with your server's API key from the Bloxlink dashboard. Bloxlink's server keys only work for their own server, so the block updates the member in the server the flow runs in, unless you set another server ID. Test runs don't send the update, mock the block to set its result.

<NodeInfoExplorer type="action_bloxlink_user_update" />
