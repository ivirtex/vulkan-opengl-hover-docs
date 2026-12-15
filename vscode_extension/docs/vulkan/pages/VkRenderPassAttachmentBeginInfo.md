[**VkRenderPassAttachmentBeginInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassAttachmentBeginInfo.html) — Structure specifying images to be used as framebuffer attachments

The `VkRenderPassAttachmentBeginInfo` structure is defined as:

> This functionality is superseded by [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-dynamicrendering) for more information.

```c
// Provided by VK_VERSION_1_2
typedef struct VkRenderPassAttachmentBeginInfo {
    VkStructureType       sType;
    const void*           pNext;
    uint32_t              attachmentCount;
    const VkImageView*    pAttachments;
} VkRenderPassAttachmentBeginInfo;
```

```c
// Provided by VK_KHR_imageless_framebuffer
// Equivalent to VkRenderPassAttachmentBeginInfo
typedef VkRenderPassAttachmentBeginInfo VkRenderPassAttachmentBeginInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `attachmentCount` is the number of attachments.
- `pAttachments` is a pointer to an array of `VkImageView` handles, each of which will be used as the corresponding attachment in the render pass instance.

### Valid Usage

- Each element of `pAttachments` **must** only specify a single mip level
- Each element of `pAttachments` **must** have been created with the [identity swizzle](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-views-identity-mappings)
- Each element of `pAttachments` **must** have been created with [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html)::`viewType` not equal to [VK\_IMAGE\_VIEW\_TYPE\_3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewType.html)
- Each element of `pAttachments` that is a 2D or 2D array image view taken from a 3D image **must** not be a depth/stencil format
- If [multisampled-render-to-single-sampled](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#subpass-multisampledrendertosinglesampled) is enabled for any subpass, all elements of `pAttachments` which have a sample count equal to [VK\_SAMPLE\_COUNT\_1\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlagBits.html) **must** have a format that supports the sample count specified in [VkMultisampledRenderToSingleSampledInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMultisampledRenderToSingleSampledInfoEXT.html)::`rasterizationSamples`

## See Also

[VK\_KHR\_imageless\_framebuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_imageless_framebuffer.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
