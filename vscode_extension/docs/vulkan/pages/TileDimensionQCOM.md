[**TileDimensionQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/TileDimensionQCOM.html) — Tile offset of a shader invocation

## Description

`TileDimensionQCOM`

The `TileDimensionQCOM` decoration **can** be applied to a shader input which will be filled with the width and height of the active tile.

When [per-tile execution model](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-tile-shading) is enabled, for the current shader invocation x and y components of `TileDimensionQCOM` reflect the width and height of the tile corresponding to the shader invocation.

Otherwise, the x and y components of `TileDimensionQCOM` are filled with (0,0).

### Valid Usage

- The `TileDimensionQCOM` decoration **must** be used only within the `Fragment` `Execution` `Model` or `GLCompute` `Execution` `Model`
- The variable decorated with `TileDimensionQCOM` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `TileDimensionQCOM` **must** be declared as a two-component vector of 32-bit integer values
