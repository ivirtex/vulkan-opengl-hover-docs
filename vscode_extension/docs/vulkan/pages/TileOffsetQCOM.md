[**TileOffsetQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/TileOffsetQCOM.html) — Tile offset of a shader invocation

## Description

`TileOffsetQCOM`

The `TileOffsetQCOM` decoration **can** be applied to a shader input which will be filled with the framebuffer coordinates of the active tile.

When [per-tile execution model](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-tile-shading) is enabled, for the current shader invocation x and y components of `TileOffsetQCOM` reflect the framebuffer integer coordinates of the top-left texel of the tile corresponding to the shader invocation.

Otherwise, the x and y components of `TileOffsetQCOM` are filled with (0,0).

### Valid Usage

- The `TileOffsetQCOM` decoration **must** be used only within the `Fragment` `Execution` `Model` or `GLCompute` `Execution` `Model`
- The variable decorated with `TileOffsetQCOM` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `TileOffsetQCOM` **must** be declared as a two-component vector of 32-bit integer values
