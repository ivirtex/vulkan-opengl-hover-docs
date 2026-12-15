[**vkCmdDispatchTileQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchTileQCOM.html) — Dispatch per-tile work items

To record an area-based dispatch, call:

```c
// Provided by VK_QCOM_tile_shading
void vkCmdDispatchTileQCOM(
    VkCommandBuffer commandBuffer,
    const VkDispatchTileInfoQCOM* pDispatchTileInfo);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `pDispatchTileInfo` is a pointer to a [VkDispatchTileInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchTileInfoQCOM.html) structure containing information about the area-based dispatch.

## Description

This command operates in the [per-tile execution model](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-per-tile-execution-model), invoking a separate dispatch for each *covered tile*. The global workgroup count and local workgroup size of each dispatch are defined by the implementation to efficiently iterate over a uniform grid of pixel blocks within the area of its *active tile*.

Each shader invocation operates on a single pixel block and its size is determined by the shader’s tiling rate, which **must** be defined by shaders executed by this command. The `TileShadingRateQCOM` execution mode operand defines the shader’s tiling rate. Its `x` and `y` **must** be a power of two and less than or equal to the [maxTileShadingRate](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxTileShadingRate) limit. Its `z` **must** be less than or equal to the active tile’s depth as reported by [VK\_QCOM\_tile\_properties](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_tile_properties.html), and [VkTilePropertiesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTilePropertiesQCOM.html).tileSize.z % `TileShadingRateQCOM`::`z` **must** equal `0`.

The start location of the shader invocation’s pixel block is vec3(`TileOffsetQCOM`, 0) + (`GlobalInvocationId` * `TileShadingRateQCOM`).

Shader invocations **can** perform tile attachment load/store operations at any location within the *active tile*, but the most efficient access **may** be limited to fragment locations within and local to the shader invocation’s pixel block.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchTileQCOM.html#_description)

### Host Synchronization

- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Inside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdDispatchTileQCOM is affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_QCOM\_tile\_shading](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_tile_shading.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDispatchTileInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchTileInfoQCOM.html)
