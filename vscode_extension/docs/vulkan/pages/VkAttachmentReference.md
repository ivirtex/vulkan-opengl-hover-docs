[**VkAttachmentReference**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentReference.html) — Structure specifying an attachment reference

The `VkAttachmentReference` structure is defined as:

> This functionality is superseded by [VkAttachmentReference2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#VkAttachmentReference2). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-renderpass2) for more information.

```c
// Provided by VK_VERSION_1_0
typedef struct VkAttachmentReference {
    uint32_t         attachment;
    VkImageLayout    layout;
} VkAttachmentReference;
```

## Members

- `attachment` is either an integer value identifying an attachment at the corresponding index in [VkRenderPassCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo.html)::`pAttachments`, or [VK\_ATTACHMENT\_UNUSED](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ATTACHMENT_UNUSED.html) to signify that this attachment is not used.
- `layout` is a [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) value specifying the layout the attachment uses during the subpass.

### Valid Usage

- If `attachment` is not [VK\_ATTACHMENT\_UNUSED](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ATTACHMENT_UNUSED.html), `layout` **must** not be [VK\_IMAGE\_LAYOUT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_ZERO\_INITIALIZED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_PREINITIALIZED](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), or [VK\_IMAGE\_LAYOUT\_PRESENT\_SRC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- If the [`separateDepthStencilLayouts`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-separateDepthStencilLayouts) feature is not enabled, and `attachment` is not [VK\_ATTACHMENT\_UNUSED](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ATTACHMENT_UNUSED.html), `layout` **must** not be [VK\_IMAGE\_LAYOUT\_DEPTH\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_DEPTH\_READ\_ONLY\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_STENCIL\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), or [VK\_IMAGE\_LAYOUT\_STENCIL\_READ\_ONLY\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- If the [`synchronization2`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-synchronization2) feature is not enabled, `layout` **must** not be [VK\_IMAGE\_LAYOUT\_ATTACHMENT\_OPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) or [VK\_IMAGE\_LAYOUT\_READ\_ONLY\_OPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- If the [`attachmentFeedbackLoopLayout`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-attachmentFeedbackLoopLayout) feature is not enabled, `layout` **must** not be [VK\_IMAGE\_LAYOUT\_ATTACHMENT\_FEEDBACK\_LOOP\_OPTIMAL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- If the [`dynamicRenderingLocalRead`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-dynamicRenderingLocalRead) feature is not enabled, `layout` **must** not be [VK\_IMAGE\_LAYOUT\_RENDERING\_LOCAL\_READ](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VkRenderPassFragmentDensityMapCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassFragmentDensityMapCreateInfoEXT.html), [VkSubpassDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescription.html)
