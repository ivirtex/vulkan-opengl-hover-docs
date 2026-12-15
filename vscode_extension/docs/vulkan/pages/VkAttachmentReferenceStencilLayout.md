[**VkAttachmentReferenceStencilLayout**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentReferenceStencilLayout.html) — Structure specifying an attachment description

The `VkAttachmentReferenceStencilLayout` structure is defined as:

```c
// Provided by VK_VERSION_1_2
typedef struct VkAttachmentReferenceStencilLayout {
    VkStructureType sType;
    void* pNext;
    VkImageLayout stencilLayout;
} VkAttachmentReferenceStencilLayout;
```

```c
// Provided by VK_KHR_separate_depth_stencil_layouts
// Equivalent to VkAttachmentReferenceStencilLayout
typedef VkAttachmentReferenceStencilLayout VkAttachmentReferenceStencilLayoutKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `stencilLayout` is a [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) value specifying the layout the stencil aspect of the attachment uses during the subpass.

### Valid Usage

- `stencilLayout` **must** not be [VK\_IMAGE\_LAYOUT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_PREINITIALIZED](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_COLOR\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_DEPTH\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_DEPTH\_READ\_ONLY\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_DEPTH\_STENCIL\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_DEPTH\_STENCIL\_READ\_ONLY\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_DEPTH\_ATTACHMENT\_STENCIL\_READ\_ONLY\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_DEPTH\_READ\_ONLY\_STENCIL\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), or [VK\_IMAGE\_LAYOUT\_PRESENT\_SRC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)

## See Also

[VK\_KHR\_separate\_depth\_stencil\_layouts](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_separate_depth_stencil_layouts.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
