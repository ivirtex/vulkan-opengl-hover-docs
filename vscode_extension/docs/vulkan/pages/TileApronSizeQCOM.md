[**TileApronSizeQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/TileApronSizeQCOM.html) — Tile apron size of a shader invocation

## Description

`TileApronSizeQCOM`

The `TileApronSizeQCOM` decoration **can** be applied to a shader input which will be filled with the width and height of the active tile’s apron.

If [per-tile execution model](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-tile-shading) is enabled for the current shader invocation, and is executing in a dynamic render pass or is executing in a subpass where [VK\_SUBPASS\_DESCRIPTION\_TILE\_SHADING\_APRON\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionFlagBits.html) is included in its `flags`, x and y components of `TileApronSizeQCOM` reflect the width and height of the tile apron corresponding to the shader invocation.

Otherwise, the x and y components of `TileApronSizeQCOM` are filled with (0,0).

### Valid Usage

- The `TileApronSizeQCOM` decoration **must** be used only within the `Fragment` `Execution` `Model` or `GLCompute` `Execution` `Model`
- The variable decorated with `TileApronSizeQCOM` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `TileApronSizeQCOM` **must** be declared as a two-component vector of 32-bit integer values
