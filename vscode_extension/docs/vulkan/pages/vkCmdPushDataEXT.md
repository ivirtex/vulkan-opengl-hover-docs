[**vkCmdPushDataEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushDataEXT.html) — Update the values of push data

To update push data when using descriptor heaps, call:

```c
// Provided by VK_EXT_descriptor_heap
void vkCmdPushDataEXT(
    VkCommandBuffer commandBuffer,
    const VkPushDataInfoEXT* pPushDataInfo);
```

## Parameters

- `commandBuffer` is the command buffer in which the push data update will be recorded.
- `pPushDataInfo` is a pointer to a [VkPushDataInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushDataInfoEXT.html) structure.

## Description

When `vkCmdPushDataEXT` is recorded, it [immediately invalidates all non-heap descriptor state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptorheaps-invalidate-sets). Similarly, recording any non-heap descriptor state commands immediately invalidates state set by this command.

All push data is available to all shaders using the existing `PushConstant` `Storage` `Class`.

> Device addresses in push data are intended as the fast path for shader-constant data that does not fit into push data directly. These addresses can also be mapped to an existing buffer declaration in the shader using [set and binding decorations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptorheaps-bindings), which will be the preferred path for some implementations initially, though such implementations are expected to lean less on this mechanism over time.

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** State

### Conditional Rendering

vkCmdPushDataEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkPushDataInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushDataInfoEXT.html)
