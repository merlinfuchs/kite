---
sidebar_position: 42
---

import EmbedFlowNode from "../../../../src/components/EmbedFlowNode";
import NodeInfoExplorer from "../../../../src/components/NodeInfoExplorer";

# Play audio

<EmbedFlowNode type="action_voice_audio_play" />

The `Play audio` block makes your app join a voice channel and play a sound in it. If the app is already in a voice channel in that server, it moves to the new one. If it already plays something in the server, that stops and the new sound plays instead. This block needs Kite Plus or a higher plan.

Upload the **Sound** in the block's settings, like an MP3, M4A, WAV or OGG file of up to 2 minutes and 8 MB. Kite converts it once when you upload it and evens out its volume, so all sounds play about equally loud. Uploaded sounds count toward your app's file storage.

To play a file that users send instead, like an attachment argument of a command, click **Use a placeholder instead** under the upload button and enter a placeholder like `{{arg('file')}}`, or any other URL of an audio file. The file is downloaded and converted each time the block runs, with the same limits of 2 minutes and 8 MB, and isn't stored in your app. If it isn't an audio file Kite can read, the block fails. Click **Upload a sound instead** to go back to an uploaded sound.

The block finishes as soon as the sound starts playing, so the blocks after it run while it plays. With **Leave When Done**, the app leaves the voice channel once the sound ended, otherwise it stays until a [Leave voice channel](./action_voice_channel_leave.md) block runs. Use [Stop audio](./action_voice_audio_stop.md) to stop the sound early.

Playing audio doesn't work in stage channels. Your app needs the Connect and Speak permissions in the voice channel. The sound stops when Kite restarts.

To protect your app's connection to Discord, this block shares a rate limit with the other blocks that change the status or voice state. Your app can run 5 of them at once, then one every 10 seconds. Runs over the limit fail.

<NodeInfoExplorer type="action_voice_audio_play" />
