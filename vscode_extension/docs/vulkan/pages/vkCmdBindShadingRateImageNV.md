[**vkCmdBindShadingRateImageNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindShadingRateImageNV.html) — Bind a shading rate image on a command buffer

When shading rate image usage is enabled in the bound pipeline, the pipeline uses a shading rate image specified by the command:

```c
// Provided by VK_NV_shading_rate_image
void vkCmdBindShadingRateImageNV(
    VkCommandBuffer commandBuffer,
    VkImageView imageView,
    VkImageLayout imageLayout);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `imageView` is an image view handle specifying the shading rate image. `imageView` **may** be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), which is equivalent to specifying a view of an image filled with zero values.
- `imageLayout` is the layout that the image subresources accessible from `imageView` will be in when the shading rate image is accessed.

### Valid Usage

- The [`shadingRateImage`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shadingRateImage) feature **must** be enabled
- If `imageView` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), it **must** be a valid [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html) handle of type [VK\_IMAGE\_VIEW\_TYPE\_2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewType.html) or [VK\_IMAGE\_VIEW\_TYPE\_2D\_ARRAY](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewType.html)
- If `imageView` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), it **must** have a format of [VK\_FORMAT\_R8\_UINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- If `imageView` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), it **must** have been created with the [VK\_IMAGE\_USAGE\_SHADING\_RATE\_IMAGE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) usage flag set
- If `imageView` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), `imageLayout` **must** match the actual [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) of each subresource accessible from `imageView` at the time the subresource is accessed
- If `imageView` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), `imageLayout` **must** be [VK\_IMAGE\_LAYOUT\_SHADING\_RATE\_OPTIMAL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) or [VK\_IMAGE\_LAYOUT\_GENERAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** State

### Conditional Rendering

vkCmdBindShadingRateImageNV is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_NV\_shading\_rate\_image](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_shading_rate_image.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html)
