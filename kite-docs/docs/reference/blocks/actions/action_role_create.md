---
sidebar_position: 17.1
---

import EmbedFlowNode from "../../../../src/components/EmbedFlowNode";
import NodeInfoExplorer from "../../../../src/components/NodeInfoExplorer";

# Create role

<EmbedFlowNode type="action_role_create" />

The `Create role` block creates a new role in the server the flow runs in, or in another server by its ID.

The color can be picked with the color picker, or set with a placeholder that gives a hex code like `#ff0000` or a number like `16711680`.

The result is the created role, so later blocks can use e.g. `{{ result('role').id }}` to give it to a member.

## Role icon

The icon shows next to the names of members with the role. The server needs [boost level 2](https://support.discord.com/hc/en-us/articles/4409571023639) for it, otherwise the block fails. The `Icon` setting takes one of these:

- An image, either uploaded with the upload button or given as a URL. It has to be a PNG, JPEG, GIF or WebP up to 256 KB, and looks best at 64x64 pixels.
- A standard emoji like 🔥, picked with the emoji button.
- A custom emoji. Kite uses its image as the icon.
- A placeholder that gives one of these, like `{{ arg('icon') }}` for an attachment or text argument of a command.

Leave it empty for no icon.

<NodeInfoExplorer type="action_role_create" />
