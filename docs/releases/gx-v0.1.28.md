Shaiya GX gx-v0.1.28 adds an OpenGL 3.3 Core compatibility renderer for Linux and Windows. Auto mode tries Vulkan 1.3 first and falls back to OpenGL if Vulkan cannot start. Choose a renderer and restart from the graphics settings, or set `RENDERER=AUTO`, `RENDERER=VULKAN` or `RENDERER=OPENGL` under `[GX]` in `CONFIG.INI`.

## Client

- Spread uploads and retirement of field assets across frames. Prepare resident map geometry before it comes into view and group map draws in both renderers.
- Reveal large crowds progressively during play. On map entry, keep the loading screen open while the initial group of nearby players is prepared.
- Batch characters, cloaks, equipment, enchanted weapon effects and HUD sprites in OpenGL 3.3.
- Restore the teleport departure animation and resolve the destination height. GM map clicks remain instant and retain the camera.
- Restore body-specific cape collision profiles and show explicit login failure messages.

## GX Server

- GM test bots wear matching armor and class-appropriate +10 weapons. The client shows combat numbers for the full group.

The GitHub archives contain the client and server binaries for both operating systems, external fonts and the distributable server seed. Supply compatible original client data separately. Verify the archives against `SHA256SUMS.txt`.
