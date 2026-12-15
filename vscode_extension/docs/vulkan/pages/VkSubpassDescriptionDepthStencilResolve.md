[**VkSubpassDescriptionDepthStencilResolve**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionDepthStencilResolve.html) — Structure specifying depth/stencil resolve operations for a subpass

The `VkSubpassDescriptionDepthStencilResolve` structure is defined as:

> This functionality is superseded by [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-dynamicrendering) for more information.

```c
// Provided by VK_VERSION_1_2
typedef struct VkSubpassDescriptionDepthStencilResolve {
    VkStructureType                  sType;
    const void*                      pNext;
    VkResolveModeFlagBits            depthResolveMode;
    VkResolveModeFlagBits            stencilResolveMode;
    const VkAttachmentReference2*    pDepthStencilResolveAttachment;
} VkSubpassDescriptionDepthStencilResolve;
```

```c
// Provided by VK_KHR_depth_stencil_resolve
// Equivalent to VkSubpassDescriptionDepthStencilResolve
typedef VkSubpassDescriptionDepthStencilResolve VkSubpassDescriptionDepthStencilResolveKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `depthResolveMode` is a [VkResolveModeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBits.html) value describing the depth resolve mode.
- `stencilResolveMode` is a [VkResolveModeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBits.html) value describing the stencil resolve mode.
- `pDepthStencilResolveAttachment` is `NULL` or a pointer to a [VkAttachmentReference2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentReference2.html) structure defining the depth/stencil resolve attachment for this subpass and its layout.

## Description

If the `pNext` chain of [VkSubpassDescription2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescription2.html) includes a `VkSubpassDescriptionDepthStencilResolve` structure, then that structure describes [multisample resolve operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-resolve-operations) for the depth/stencil attachment in a subpass. If this structure is not included in the `pNext` chain of [VkSubpassDescription2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescription2.html), or if it is and either `pDepthStencilResolveAttachment` is `NULL` or its attachment index is [VK\_ATTACHMENT\_UNUSED](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ATTACHMENT_UNUSED.html), it indicates that no depth/stencil resolve attachment will be used in the subpass.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionDepthStencilResolve.html#_description)

## See Also

[VK\_KHR\_depth\_stencil\_resolve](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_depth_stencil_resolve.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkAttachmentReference2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentReference2.html), [VkResolveModeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBits.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
