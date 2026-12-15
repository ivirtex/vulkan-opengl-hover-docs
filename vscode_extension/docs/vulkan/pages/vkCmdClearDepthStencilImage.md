[**vkCmdClearDepthStencilImage**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdClearDepthStencilImage.html) — Fill regions of a combined depth/stencil image

To clear one or more subranges of a depth/stencil image, call:

```c
// Provided by VK_VERSION_1_0
void vkCmdClearDepthStencilImage(
    VkCommandBuffer commandBuffer,
    VkImage image,
    VkImageLayout imageLayout,
    const VkClearDepthStencilValue* pDepthStencil,
    uint32_t rangeCount,
    const VkImageSubresourceRange* pRanges);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `image` is the image to be cleared.
- `imageLayout` specifies the current layout of the image subresource ranges to be cleared, and **must** be [VK\_IMAGE\_LAYOUT\_GENERAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) or [VK\_IMAGE\_LAYOUT\_TRANSFER\_DST\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html).
- `pDepthStencil` is a pointer to a [VkClearDepthStencilValue](https://docs.vulkan.org/refpages/latest/refpages/source/VkClearDepthStencilValue.html) structure containing the values that the depth and stencil image subresource ranges will be cleared to (see [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#clears-values](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#clears-values) below).
- `rangeCount` is the number of image subresource range structures in `pRanges`.
- `pRanges` is a pointer to an array of [VkImageSubresourceRange](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresourceRange.html) structures describing a range of mipmap levels, array layers, and aspects to be cleared, as described in [Image Views](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-views).

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdClearDepthStencilImage.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Outside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdClearDepthStencilImage is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkClearDepthStencilValue](https://docs.vulkan.org/refpages/latest/refpages/source/VkClearDepthStencilValue.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VkImageSubresourceRange](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresourceRange.html)
