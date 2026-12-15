[**vkCmdBeginRendering**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRendering.html) — Begin a dynamic render pass instance

To begin a render pass instance, call:

```c
// Provided by VK_VERSION_1_3
void vkCmdBeginRendering(
    VkCommandBuffer commandBuffer,
    const VkRenderingInfo* pRenderingInfo);
```

```c
// Provided by VK_KHR_dynamic_rendering
// Equivalent to vkCmdBeginRendering
void vkCmdBeginRenderingKHR(
    VkCommandBuffer commandBuffer,
    const VkRenderingInfo* pRenderingInfo);
```

## Parameters

- `commandBuffer` is the command buffer in which to record the command.
- `pRenderingInfo` is a pointer to a [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html) structure specifying details of the render pass instance to begin.

## Description

After beginning a render pass instance, the command buffer is ready to record [draw commands](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing).

If `pRenderingInfo->flags` includes [VK\_RENDERING\_RESUMING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html) then this render pass is resumed from a render pass instance that has been suspended earlier in [submission order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-submission-order).

If there is an instance of [VkTileMemorySizeInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTileMemorySizeInfoQCOM.html) included in the `pNext` chain of [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html), the structure is ignored.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRendering.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Outside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action, State

### Conditional Rendering

vkCmdBeginRendering is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_dynamic\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html)
