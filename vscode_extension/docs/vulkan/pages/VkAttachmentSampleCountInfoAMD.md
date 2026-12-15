[**VkAttachmentSampleCountInfoAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentSampleCountInfoAMD.html) — Structure specifying command buffer inheritance info for dynamic render pass instances

The `VkAttachmentSampleCountInfoAMD` or `VkAttachmentSampleCountInfoNV` structure is defined as:

```c
// Provided by VK_AMD_mixed_attachment_samples with VK_VERSION_1_3 or VK_KHR_dynamic_rendering
typedef struct VkAttachmentSampleCountInfoAMD {
    VkStructureType sType;
    const void* pNext;
    uint32_t colorAttachmentCount;
    const VkSampleCountFlagBits* pColorAttachmentSamples;
    VkSampleCountFlagBits depthStencilAttachmentSamples;
} VkAttachmentSampleCountInfoAMD;
```

```c
// Provided by VK_NV_framebuffer_mixed_samples with VK_VERSION_1_3 or VK_KHR_dynamic_rendering
// Equivalent to VkAttachmentSampleCountInfoAMD
typedef VkAttachmentSampleCountInfoAMD VkAttachmentSampleCountInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `colorAttachmentCount` is the number of color attachments specified in a render pass instance.
- `pColorAttachmentSamples` is a pointer to an array of [VkSampleCountFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlagBits.html) values defining the sample count of color attachments.
- `depthStencilAttachmentSamples` is a [VkSampleCountFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlagBits.html) value defining the sample count of a depth/stencil attachment.

## Description

If [VkCommandBufferInheritanceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceInfo.html)::`renderPass` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), [VK\_COMMAND\_BUFFER\_USAGE\_RENDER\_PASS\_CONTINUE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferUsageFlagBits.html) is specified in [VkCommandBufferBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferBeginInfo.html)::`flags`, and the `pNext` chain of [VkCommandBufferInheritanceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceInfo.html) includes `VkAttachmentSampleCountInfoAMD`, then this structure defines the sample counts of each attachment within the render pass instance. If `VkAttachmentSampleCountInfoAMD` is not included, the value of [VkCommandBufferInheritanceRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceRenderingInfo.html)::`rasterizationSamples` is used as the sample count for each attachment. If [VkCommandBufferInheritanceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceInfo.html)::`renderPass` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), or [VK\_COMMAND\_BUFFER\_USAGE\_RENDER\_PASS\_CONTINUE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferUsageFlagBits.html) is not specified in [VkCommandBufferBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferBeginInfo.html)::`flags`, parameters of this structure are ignored.

`VkAttachmentSampleCountInfoAMD` **can** also be included in the `pNext` chain of [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html). When a graphics pipeline is created without a [VkRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPass.html), if this structure is included in the `pNext` chain of [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html), it specifies the sample count of attachments used for rendering. If this structure is not specified, and the pipeline does not include a [VkRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPass.html), the value of [VkPipelineMultisampleStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineMultisampleStateCreateInfo.html)::`rasterizationSamples` is used as the sample count for each attachment. If a graphics pipeline is created with a valid [VkRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPass.html), parameters of this structure are ignored.

## See Also

[VK\_AMD\_mixed\_attachment\_samples](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_mixed_attachment_samples.html), [VK\_KHR\_dynamic\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering.html), [VK\_NV\_framebuffer\_mixed\_samples](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_framebuffer_mixed_samples.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkSampleCountFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlagBits.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
