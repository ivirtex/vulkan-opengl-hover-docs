[**VkFramebufferCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferCreateInfo.html) — Structure specifying parameters of a newly created framebuffer

The `VkFramebufferCreateInfo` structure is defined as:

> This functionality is superseded by [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-dynamicrendering) for more information.

```c
// Provided by VK_VERSION_1_0
typedef struct VkFramebufferCreateInfo {
    VkStructureType             sType;
    const void*                 pNext;
    VkFramebufferCreateFlags    flags;
    VkRenderPass                renderPass;
    uint32_t                    attachmentCount;
    const VkImageView*          pAttachments;
    uint32_t                    width;
    uint32_t                    height;
    uint32_t                    layers;
} VkFramebufferCreateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkFramebufferCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferCreateFlagBits.html).
- `renderPass` is a render pass defining what render passes the framebuffer will be compatible with. See [Render Pass Compatibility](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-compatibility) for details. The implementation **must** not access this object outside of the duration of the command this structure is passed to.
- `attachmentCount` is the number of attachments.
- `pAttachments` is a pointer to an array of [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html) handles, each of which will be used as the corresponding attachment in a render pass instance. If `flags` includes [VK\_FRAMEBUFFER\_CREATE\_IMAGELESS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferCreateFlagBits.html), this parameter is ignored.
- `width`, `height` and `layers` define the dimensions of the framebuffer. If the render pass uses multiview, then `layers` **must** be one and each attachment requires a number of layers that is greater than the maximum bit index set in the view mask in the subpasses in which it is used.

## Description

For any depth/stencil attachments used by this framebuffer in `pAttachments`, or set later through [VkRenderPassAttachmentBeginInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassAttachmentBeginInfoKHR.html)::`pAttachments`, the `aspectMask` is ignored.

It is legal for a subpass to use no color or depth/stencil attachments, either because it has no attachment references or because all of them are [VK\_ATTACHMENT\_UNUSED](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ATTACHMENT_UNUSED.html). This kind of subpass **can** use shader side effects such as image stores and atomics to produce an output. In this case, the subpass continues to use the `width`, `height`, and `layers` of the framebuffer to define the dimensions of the rendering area, and the `rasterizationSamples` from each pipeline’s [VkPipelineMultisampleStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineMultisampleStateCreateInfo.html) to define the number of samples used in rasterization; however, if [VkPhysicalDeviceFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures.html)::`variableMultisampleRate` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), then all pipelines to be bound with the subpass **must** have the same value for [VkPipelineMultisampleStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineMultisampleStateCreateInfo.html)::`rasterizationSamples`. In all such cases, `rasterizationSamples` **must** be a valid [VkSampleCountFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlagBits.html) value that is set in [VkPhysicalDeviceLimits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLimits.html)::`framebufferNoAttachmentsSampleCounts`.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferCreateInfo.html#_description)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkFramebufferCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferCreateFlags.html), [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html), [VkRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPass.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateFramebuffer](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateFramebuffer.html)
