[**VkAttachmentDescriptionStencilLayout**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescriptionStencilLayout.html) — Structure specifying an attachment description

The `VkAttachmentDescriptionStencilLayout` structure is defined as:

> This functionality is superseded by [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-dynamicrendering) for more information.

```c
// Provided by VK_VERSION_1_2
typedef struct VkAttachmentDescriptionStencilLayout {
    VkStructureType    sType;
    void*              pNext;
    VkImageLayout      stencilInitialLayout;
    VkImageLayout      stencilFinalLayout;
} VkAttachmentDescriptionStencilLayout;
```

```c
// Provided by VK_KHR_separate_depth_stencil_layouts
// Equivalent to VkAttachmentDescriptionStencilLayout
typedef VkAttachmentDescriptionStencilLayout VkAttachmentDescriptionStencilLayoutKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `stencilInitialLayout` is the layout the stencil aspect of the attachment image subresource will be in when a render pass instance begins.
- `stencilFinalLayout` is the layout the stencil aspect of the attachment image subresource will be transitioned to when a render pass instance ends.

### Valid Usage

- `stencilInitialLayout` **must** not be [VK\_IMAGE\_LAYOUT\_COLOR\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_DEPTH\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_DEPTH\_READ\_ONLY\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_DEPTH\_STENCIL\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_DEPTH\_STENCIL\_READ\_ONLY\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_DEPTH\_ATTACHMENT\_STENCIL\_READ\_ONLY\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), or [VK\_IMAGE\_LAYOUT\_DEPTH\_READ\_ONLY\_STENCIL\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- `stencilFinalLayout` **must** not be [VK\_IMAGE\_LAYOUT\_COLOR\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_DEPTH\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_DEPTH\_READ\_ONLY\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_DEPTH\_STENCIL\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_DEPTH\_STENCIL\_READ\_ONLY\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_DEPTH\_ATTACHMENT\_STENCIL\_READ\_ONLY\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), or [VK\_IMAGE\_LAYOUT\_DEPTH\_READ\_ONLY\_STENCIL\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- `stencilFinalLayout` **must** not be [VK\_IMAGE\_LAYOUT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) or [VK\_IMAGE\_LAYOUT\_ZERO\_INITIALIZED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) or [VK\_IMAGE\_LAYOUT\_PREINITIALIZED](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)

## See Also

[VK\_KHR\_separate\_depth\_stencil\_layouts](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_separate_depth_stencil_layouts.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
