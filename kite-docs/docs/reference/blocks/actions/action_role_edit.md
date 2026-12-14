---
sidebar_position: 17.2
---

import EmbedFlowNode from "../../../../src/components/EmbedFlowNode";
import NodeInfoExplorer from "../../../../src/components/NodeInfoExplorer";

# Edit role

<EmbedFlowNode type="action_role_edit" />

The `Edit role` block changes the name, permissions, color, or other settings of a role in the server the flow runs in, or in another server by its ID.

Settings you leave empty keep what the role already has, so you only need to fill in what should change.

The color can be picked with the color picker, or set with a placeholder that gives a hex code like `#ff0000` or a number like `16711680`.

The result is the edited role, so later blocks can use e.g. `{{ result('role').name }}`.

## Role icon

The icon shows next to the names of members with the role. The server needs [boost level 2](https://support.discord.com/hc/en-us/articles/4409571023639) for it, otherwise the block fails. The `Icon` setting takes one of these:

- An image, either uploaded with the upload button or given as a URL. It has to be a PNG, JPEG, GIF or WebP up to 256 KB, and looks best at 64x64 pixels.
- A standard emoji like 🔥, picked with the emoji button.
- A custom emoji. Kite uses its image as the icon.
- A placeholder that gives one of these, like `{{ arg('icon') }}` for an attachment or text argument of a command.

Leave it empty to keep the current icon, or enter `none` to remove it.

<NodeInfoExplorer type="action_role_edit" />
