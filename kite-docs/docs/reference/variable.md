---
sidebar_position: 4
---

# Stored variables

With stored variables you can store information across commands, events, and message templates.

They can be accessed in commands or event listeners using the "Set variable" or "Get variable" blocks.

Variables can be scoped by a key, which can be anything. Common examples are a user ID, channel ID, or server ID. This allows you to store multiple values in the same variable and access them later.

Blocks that use a scoped variable need a scope. They fail when it's empty, like `{{user.id}}` in an event without a user. Blocks that use a variable that isn't scoped ignore their scope.

Each value can be up to 64 KB, about 60,000 characters of text. A block that would make a value larger fails, and the value stays as it was. For text that grows on every run, like a chat history for an AI block, keep only the latest part, like the last 20 messages.

You can enable **Auto-delete stored value** when creating a variable or in its settings to automatically delete each stored value after it hasn't been updated for a set duration (from 1 minute up to 365 days, using presets like `5 minutes`, `15 minutes`, `30 minutes`, `1 hour`, `6 hours`, `24 hours`, `3 days`, `7 days`, `30 days`, `90 days`, or a custom duration). Updating a value resets its timer.

![Example Variable](./img/example-variable.webp)

## Viewing and editing values

Open a variable in the dashboard and scroll to **Stored Values** to see what your flows have stored in it. For a scoped variable there is one row per scope, most recently updated first, and you can search by scope to find a specific user, channel, or server.

From there you can:

- **Add** a value for a new scope, or set the value of a variable that isn't scoped.
- **Edit** a value. Pick the type that matches how your flows use it: Text, Number, True / False, or JSON for lists and objects.
- **Delete** a value. Flows will then find the variable empty for that scope.

Changes apply to flows that run after you save. A flow that changes the same value afterwards overwrites your edit.

Values that hold a Discord object, like a user or message stored from another block's result, and very large values can be viewed and deleted but not edited.
