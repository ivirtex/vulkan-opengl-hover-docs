[**vkCmdBindInvocationMaskHUAWEI**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindInvocationMaskHUAWEI.html) — Bind an invocation mask image on a command buffer

When invocation mask image usage is enabled in the bound ray tracing pipeline, the pipeline uses an invocation mask image specified by the command:

```c
// Provided by VK_HUAWEI_invocation_mask
void vkCmdBindInvocationMaskHUAWEI(
    VkCommandBuffer commandBuffer,
    VkImageView imageView,
    VkImageLayout imageLayout);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `imageView` is an image view handle specifying the invocation mask image. `imageView` **may** be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), which is equivalent to specifying a view of an image filled with ones value.
- `imageLayout` is the layout that the image subresources accessible from `imageView` will be in when the invocation mask image is accessed.

### Valid Usage

- The [`invocationMask`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-invocationMask) feature **must** be enabled
- If `imageView` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), it **must** be a valid [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html) handle of type [VK\_IMAGE\_VIEW\_TYPE\_2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewType.html)
- If `imageView` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), it **must** have a format of [VK\_FORMAT\_R8\_UINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- If `imageView` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), it **must** have been created with the [VK\_IMAGE\_USAGE\_INVOCATION\_MASK\_BIT\_HUAWEI](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) usage flag set
- If `imageView` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), `imageLayout` **must** be [VK\_IMAGE\_LAYOUT\_GENERAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- Thread mask image resolution **must** match the `width` and `height` in [vkCmdTraceRaysKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdTraceRaysKHR.html)
- Each element in the invocation mask image **must** have the value `0` or `1`. The value 1 means the invocation is active
- `depth` in [vkCmdTraceRaysKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdTraceRaysKHR.html) **must** be 1

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Outside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT
- **Command Type** State

### Conditional Rendering

vkCmdBindInvocationMaskHUAWEI is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_HUAWEI\_invocation\_mask](https://docs.vulkan.org/refpages/latest/refpages/source/VK_HUAWEI_invocation_mask.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html)
