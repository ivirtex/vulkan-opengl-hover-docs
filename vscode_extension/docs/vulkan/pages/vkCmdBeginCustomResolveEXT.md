[**vkCmdBeginCustomResolveEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginCustomResolveEXT.html) — Begins a shader resolve operation

To begin resolving attachments using render pass draws, call:

```c
// Provided by VK_EXT_custom_resolve with VK_KHR_dynamic_rendering or VK_VERSION_1_3
void vkCmdBeginCustomResolveEXT(
    VkCommandBuffer commandBuffer,
    const VkBeginCustomResolveInfoEXT* pBeginCustomResolveInfo);
```

## Parameters

- `commandBuffer` is the command buffer in which to record the command.
- `pBeginCustomResolveInfo` is an optional struct with which to extend functionality.

## Description

Following this call, any `resolveImageView` with `resolveMode` set to [VK\_RESOLVE\_MODE\_CUSTOM\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html) will be written by outputs which would otherwise have written to the `imageView` image until the end of the current render pass instance.

Following this call, the fragment area **may** be reduced to (1,1) if a fragment density map is attached. If this occurs, reads of input attachments mapped to a color, depth, or stencil attachment return the value for the original larger fragment containing the smaller fragment. Reads of input attachments not mapped to a color, depth, or stencil attachment use the new fragment area.

> Because the content of any depth/stencil resolve attachment as well as any color resolve attachment is [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) at the beginning of a resolve operation, any depth testing, stencil testing, or blending operation which sources these [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) values also result in [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison).

During a custom resolve pass, multiple fragment invocations writing to the same (x, y, layer, view, sample) coordinate, i.e. overdraw, will produce undefined behavior.

> Implementations are allowed to implement custom resolve attachment writes through other mechanisms than framebuffer attachment writes, which would normally obey rules of rasterization order.

### Valid Usage

- The current render pass instance **must** have been started or resumed by [vkCmdBeginRendering](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRendering.html) in this `commandBuffer`
- [vkCmdBeginCustomResolveEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginCustomResolveEXT.html) **must** not have already been recorded in the current render pass instance
- The current render pass instance **must** have specified [VK\_RENDERING\_CUSTOM\_RESOLVE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html)
- The current render pass instance **must** not have specified [VK\_RENDERING\_SUSPENDING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Inside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdBeginCustomResolveEXT is affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_custom\_resolve](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_custom_resolve.html), [VK\_KHR\_dynamic\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkBeginCustomResolveInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBeginCustomResolveInfoEXT.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html)
