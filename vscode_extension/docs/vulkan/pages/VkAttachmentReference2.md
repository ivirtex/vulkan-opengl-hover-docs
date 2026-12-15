[**VkAttachmentReference2**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentReference2.html) — Structure specifying an attachment reference

The `VkAttachmentReference2` structure is defined as:

> This functionality is superseded by [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-dynamicrendering) for more information.

```c
// Provided by VK_VERSION_1_2
typedef struct VkAttachmentReference2 {
    VkStructureType       sType;
    const void*           pNext;
    uint32_t              attachment;
    VkImageLayout         layout;
    VkImageAspectFlags    aspectMask;
} VkAttachmentReference2;
```

```c
// Provided by VK_KHR_create_renderpass2
// Equivalent to VkAttachmentReference2
typedef VkAttachmentReference2 VkAttachmentReference2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `attachment` is either an integer value identifying an attachment at the corresponding index in [VkRenderPassCreateInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo2.html)::`pAttachments`, or [VK\_ATTACHMENT\_UNUSED](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ATTACHMENT_UNUSED.html) to signify that this attachment is not used.
- `layout` is a [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) value specifying the layout the attachment uses during the subpass.
- `aspectMask` is a mask of which aspect(s) **can** be accessed within the specified subpass as an input attachment.

## Description

Parameters defined by this structure with the same name as those in [VkAttachmentReference](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentReference.html) have the identical effect to those parameters.

`aspectMask` is ignored when this structure is used to describe anything other than an input attachment reference.

If the [`separateDepthStencilLayouts`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-separateDepthStencilLayouts) feature is enabled, and `attachment` has a depth/stencil format, `layout` **can** be set to a layout that only specifies the layout of the depth aspect.

If `layout` only specifies the layout of the depth aspect of the attachment, the layout of the stencil aspect is specified by the `stencilLayout` member of a [VkAttachmentReferenceStencilLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentReferenceStencilLayout.html) structure included in the `pNext` chain. Otherwise, `layout` describes the layout for all relevant image aspects.

### Valid Usage

- If `attachment` is not [VK\_ATTACHMENT\_UNUSED](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ATTACHMENT_UNUSED.html), `layout` **must** not be [VK\_IMAGE\_LAYOUT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_ZERO\_INITIALIZED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_PREINITIALIZED](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), or [VK\_IMAGE\_LAYOUT\_PRESENT\_SRC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- If the [`separateDepthStencilLayouts`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-separateDepthStencilLayouts) feature is not enabled, and `attachment` is not [VK\_ATTACHMENT\_UNUSED](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ATTACHMENT_UNUSED.html), `layout` **must** not be [VK\_IMAGE\_LAYOUT\_DEPTH\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_DEPTH\_READ\_ONLY\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_STENCIL\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), or [VK\_IMAGE\_LAYOUT\_STENCIL\_READ\_ONLY\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- If the [`synchronization2`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-synchronization2) feature is not enabled, `layout` **must** not be [VK\_IMAGE\_LAYOUT\_ATTACHMENT\_OPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) or [VK\_IMAGE\_LAYOUT\_READ\_ONLY\_OPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- If the [`attachmentFeedbackLoopLayout`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-attachmentFeedbackLoopLayout) feature is not enabled, `layout` **must** not be [VK\_IMAGE\_LAYOUT\_ATTACHMENT\_FEEDBACK\_LOOP\_OPTIMAL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- If the [`dynamicRenderingLocalRead`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-dynamicRenderingLocalRead) feature is not enabled, `layout` **must** not be [VK\_IMAGE\_LAYOUT\_RENDERING\_LOCAL\_READ](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)

## See Also

[VK\_KHR\_create\_renderpass2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_create_renderpass2.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkFragmentShadingRateAttachmentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFragmentShadingRateAttachmentInfoKHR.html), [VkImageAspectFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlags.html), [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkSubpassDescription2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescription2.html), [VkSubpassDescriptionDepthStencilResolve](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionDepthStencilResolve.html)
