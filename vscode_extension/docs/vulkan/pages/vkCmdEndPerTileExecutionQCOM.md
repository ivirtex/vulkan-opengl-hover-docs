[**vkCmdEndPerTileExecutionQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndPerTileExecutionQCOM.html) — End per-tile execution mode

To disable per-tile execution model, call:

```c
// Provided by VK_QCOM_tile_shading
void vkCmdEndPerTileExecutionQCOM(
    VkCommandBuffer commandBuffer,
    const VkPerTileEndInfoQCOM* pPerTileEndInfo);
```

## Parameters

- `commandBuffer` is the command buffer in which to record the command.
- `pPerTileEndInfo` is a pointer to a [VkPerTileEndInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerTileEndInfoQCOM.html) structure containing information about how the *per-tile execution model* is ended.

## Description

This command disables *per-tile execution model*.

### Valid Usage

- The *per-tile execution model* **must** have been enabled in the current render pass
- The current render pass **must** be a [tile shading render pass](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-tile-shading)

### Host Synchronization

- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Inside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** State

### Conditional Rendering

vkCmdEndPerTileExecutionQCOM is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_QCOM\_tile\_shading](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_tile_shading.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkPerTileEndInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerTileEndInfoQCOM.html)
