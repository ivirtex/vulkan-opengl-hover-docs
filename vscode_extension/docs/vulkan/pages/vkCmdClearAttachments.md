[**vkCmdClearAttachments**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdClearAttachments.html) — Clear regions within bound framebuffer attachments

To clear one or more regions of color and depth/stencil attachments inside a render pass instance, call:

```c
// Provided by VK_VERSION_1_0
void vkCmdClearAttachments(
    VkCommandBuffer commandBuffer,
    uint32_t attachmentCount,
    const VkClearAttachment* pAttachments,
    uint32_t rectCount,
    const VkClearRect* pRects);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `attachmentCount` is the number of entries in the `pAttachments` array.
- `pAttachments` is a pointer to an array of [VkClearAttachment](https://docs.vulkan.org/refpages/latest/refpages/source/VkClearAttachment.html) structures defining the attachments to clear and the clear values to use.
- `rectCount` is the number of entries in the `pRects` array.
- `pRects` is a pointer to an array of [VkClearRect](https://docs.vulkan.org/refpages/latest/refpages/source/VkClearRect.html) structures defining regions to clear for every attachment in `pAttachments`.

## Description

If the render pass has a [fragment density map attachment](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-fragmentdensitymapattachment), clears follow the [operations of fragment density maps](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragmentdensitymapops) as if each clear region was a primitive which generates fragments. The clear color is applied to all pixels inside each fragment’s area regardless if the pixels lie outside of the clear region. Clears **may** have a different set of supported fragment areas than draws.

Unlike other [clear commands](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#clears), [vkCmdClearAttachments](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdClearAttachments.html) is not a transfer command. It performs its operations in [rasterization order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-order). For color attachments, the operations are executed as color attachment writes, by the [VK\_PIPELINE\_STAGE\_COLOR\_ATTACHMENT\_OUTPUT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) stage. For depth/stencil attachments, the operations are executed as [depth writes](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-depth) and [stencil writes](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-stencil) by the [VK\_PIPELINE\_STAGE\_EARLY\_FRAGMENT\_TESTS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) and [VK\_PIPELINE\_STAGE\_LATE\_FRAGMENT\_TESTS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) stages.

`vkCmdClearAttachments` is not affected by the bound pipeline state.

> It is generally preferable to clear attachments by using the [VK\_ATTACHMENT\_LOAD\_OP\_CLEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html) load operation at the start of rendering, as it is more efficient on some implementations.

If any attachment’s `aspectMask` to be cleared is not backed by an image view, the clear has no effect on that aspect.

If an attachment being cleared refers to an image view created with an `aspectMask` equal to one of [VK\_IMAGE\_ASPECT\_PLANE\_0\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html), [VK\_IMAGE\_ASPECT\_PLANE\_1\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) or [VK\_IMAGE\_ASPECT\_PLANE\_2\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html), it is considered to be [VK\_IMAGE\_ASPECT\_COLOR\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) for purposes of this command, and **must** be cleared with the [VK\_IMAGE\_ASPECT\_COLOR\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) aspect as specified by [image view creation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#image-views-plane-promotion).

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdClearAttachments.html#_description)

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

vkCmdClearAttachments is affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkClearAttachment](https://docs.vulkan.org/refpages/latest/refpages/source/VkClearAttachment.html), [VkClearRect](https://docs.vulkan.org/refpages/latest/refpages/source/VkClearRect.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html)
