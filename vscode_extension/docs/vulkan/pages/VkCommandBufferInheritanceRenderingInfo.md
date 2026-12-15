[**VkCommandBufferInheritanceRenderingInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceRenderingInfo.html) — Structure specifying command buffer inheritance info for dynamic render pass instances

The `VkCommandBufferInheritanceRenderingInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_3
typedef struct VkCommandBufferInheritanceRenderingInfo {
    VkStructureType sType;
    const void* pNext;
    VkRenderingFlags flags;
    uint32_t viewMask;
    uint32_t colorAttachmentCount;
    const VkFormat* pColorAttachmentFormats;
    VkFormat depthAttachmentFormat;
    VkFormat stencilAttachmentFormat;
    VkSampleCountFlagBits rasterizationSamples;
} VkCommandBufferInheritanceRenderingInfo;
```

```c
// Provided by VK_KHR_dynamic_rendering
// Equivalent to VkCommandBufferInheritanceRenderingInfo
typedef VkCommandBufferInheritanceRenderingInfo VkCommandBufferInheritanceRenderingInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkRenderingFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBits.html) used by the render pass instance.
- `viewMask` is the view mask used for rendering.
- `colorAttachmentCount` is the number of color attachments specified in the render pass instance.
- `pColorAttachmentFormats` is a pointer to an array of [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) values defining the format of color attachments.
- `depthAttachmentFormat` is a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) value defining the format of the depth attachment.
- `stencilAttachmentFormat` is a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) value defining the format of the stencil attachment.
- `rasterizationSamples` is a [VkSampleCountFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlagBits.html) specifying the number of samples used in rasterization.

## Description

If the `pNext` chain of [VkCommandBufferInheritanceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceInfo.html) includes a `VkCommandBufferInheritanceRenderingInfo` structure, then that structure controls parameters of dynamic render pass instances that the [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html) **can** be executed within. If [VkCommandBufferInheritanceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceInfo.html)::`renderPass` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), or [VK\_COMMAND\_BUFFER\_USAGE\_RENDER\_PASS\_CONTINUE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferUsageFlagBits.html) is not specified in [VkCommandBufferBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferBeginInfo.html)::`flags`, parameters of this structure are ignored.

If `colorAttachmentCount` is `0` and the [`variableMultisampleRate`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-variableMultisampleRate) feature is enabled, `rasterizationSamples` is ignored.

If `depthAttachmentFormat`, `stencilAttachmentFormat`, or any element of `pColorAttachmentFormats` is [VK\_FORMAT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), it indicates that the corresponding attachment is unused within the render pass and writes to those attachments are discarded.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceRenderingInfo.html#_description)

## See Also

[VK\_KHR\_dynamic\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkRenderingFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlags.html), [VkSampleCountFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlagBits.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
