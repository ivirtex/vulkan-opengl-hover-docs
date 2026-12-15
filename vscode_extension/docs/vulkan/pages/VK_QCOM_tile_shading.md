[**VK_QCOM_tile_shading**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_tile_shading.html) — device extension

## Description

This extension exposes tile shading in Vulkan. Many mobile GPUs utilize Tile-Based Deferred Rendering (TBDR) to optimize for power and performance. Conversely, most desktop GPUs use immediate-mode rendering (IM). Adreno ™ GPUs uniquely have the ability to operate in either mode, and when this extension is not enabled, the Adreno driver will select the most optimal mode (TBDR or IM) based on the workload; this feature is called FlexRender ™. When this extension is in use, FlexRender is disabled and the GPU operates exclusively in TBDR wherever possible.

The TBDR mode divides the color and depth/stencil buffer attachments into a regular grid of smaller regions called “tiles”. When a render pass instance is submitted for execution on an Adreno GPU, the rendering is split into two phases: a single “visibility pass” followed by multiple “rendering passes” where a separate render pass is issued for each tile in the framebuffer.

The “visibility pass” processes the geometry: identifies which tiles are covered by each primitive, eliminates occluded primitives and unneeded state changes, and performs other tile-specific optimizations. The primitive coverage information collected during the visibility pass is used in the subsequent “rendering pass” for each tile. During the rendering pass for each tile, any primitives that were determined not to cover the current tile are skipped.

This deferred rasterization additionally utilizes a specialized high-bandwidth on-die memory, “tile memory”. Tile memory is dramatically more efficient than other device memory. The tile memory temporarily stores the color and other attachments for each tile during rasterization. After each tile is fully rasterized, the resulting tile is typically copied to device memory backing the attachment as specified by the render pass STORE\_OP. The per-tile rendering passes occur independently for each tile, with multiple tiles potentially being processed in parallel.

This extension enables applications to leverage the power and performance of tile memory in new ways:

- Adds a mechanism for recording dispatches or draws that are guaranteed to be executed per-tile.
- Such draws bypass the above-mentioned visibility-based skipping and are guaranteed to be executed for every tile in the rendering pass.
- Shaders can declare “tile attachments” variables, providing shader access to color, depth/stencil, and input attachment pixels.
- Fragment and compute shaders can read these render pass attachments at any location within the tile. Compute shaders can also write to color attachments at any location within the tile.
- Shaders can use new built-in variables that provide the location, size, and apron region of the tile.
- A new tile dispatch command automatically scales workgroup sizes and counts to the tile size, given a desired shading rate.
- Framebuffer-local dependencies are expanded to tile-sized regions, rather than a single pixel or sample.
- A tile shading render pass can also enable tiling “aprons”. This is a specialized rendering mode where the GPU renders overlapping tiles that enable specific use cases.

## New Commands

- [vkCmdBeginPerTileExecutionQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginPerTileExecutionQCOM.html)
- [vkCmdDispatchTileQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchTileQCOM.html)
- [vkCmdEndPerTileExecutionQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndPerTileExecutionQCOM.html)

## New Structures

- [VkDispatchTileInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchTileInfoQCOM.html)
- [VkPerTileBeginInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerTileBeginInfoQCOM.html)
- [VkPerTileEndInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerTileEndInfoQCOM.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceTileShadingFeaturesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceTileShadingFeaturesQCOM.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceTileShadingPropertiesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceTileShadingPropertiesQCOM.html)
- Extending [VkRenderPassCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo.html), [VkRenderPassCreateInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo2.html), [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html), [VkCommandBufferInheritanceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceInfo.html):

  - [VkRenderPassTileShadingCreateInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassTileShadingCreateInfoQCOM.html)

## New Enums

- [VkTileShadingRenderPassFlagBitsQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTileShadingRenderPassFlagBitsQCOM.html)

## New Bitmasks

- [VkTileShadingRenderPassFlagsQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTileShadingRenderPassFlagsQCOM.html)

## New Enum Constants

- `VK_QCOM_TILE_SHADING_EXTENSION_NAME`
- `VK_QCOM_TILE_SHADING_SPEC_VERSION`
- Extending [VkAccessFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2.html):

  - [VK\_ACCESS\_2\_SHADER\_TILE\_ATTACHMENT\_READ\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_SHADER\_TILE\_ATTACHMENT\_WRITE\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DISPATCH\_TILE\_INFO\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PER\_TILE\_BEGIN\_INFO\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PER\_TILE\_END\_INFO\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_TILE\_SHADING\_FEATURES\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_TILE\_SHADING\_PROPERTIES\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RENDER\_PASS\_TILE\_SHADING\_CREATE\_INFO\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkSubpassDescriptionFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionFlagBits.html):

  - [VK\_SUBPASS\_DESCRIPTION\_TILE\_SHADING\_APRON\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionFlagBits.html)

## New or Modified Built-In Variables

- [`TileOffsetQCOM`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-tileoffset)
- [`TileDimensionQCOM`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-tilesize)
- [`TileApronSizeQCOM`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-tileapronsize)

## New SPIR-V Capabilities

- [`TileShadingQCOM`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-TileShadingQCOM)
