[**VkRenderPassCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo.html) — Structure specifying parameters of a newly created render pass

The `VkRenderPassCreateInfo` structure is defined as:

> This functionality is superseded by [VkRenderPassCreateInfo2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#VkRenderPassCreateInfo2). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-renderpass2) for more information.

```c
// Provided by VK_VERSION_1_0
typedef struct VkRenderPassCreateInfo {
    VkStructureType                   sType;
    const void*                       pNext;
    VkRenderPassCreateFlags           flags;
    uint32_t                          attachmentCount;
    const VkAttachmentDescription*    pAttachments;
    uint32_t                          subpassCount;
    const VkSubpassDescription*       pSubpasses;
    uint32_t                          dependencyCount;
    const VkSubpassDependency*        pDependencies;
} VkRenderPassCreateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkRenderPassCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateFlagBits.html).
- `attachmentCount` is the number of attachments used by this render pass.
- `pAttachments` is a pointer to an array of `attachmentCount` [VkAttachmentDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescription.html) structures describing the attachments used by the render pass.
- `subpassCount` is the number of subpasses to create.
- `pSubpasses` is a pointer to an array of `subpassCount` [VkSubpassDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescription.html) structures describing each subpass.
- `dependencyCount` is the number of memory dependencies between pairs of subpasses.
- `pDependencies` is a pointer to an array of `dependencyCount` [VkSubpassDependency](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDependency.html) structures describing dependencies between pairs of subpasses.

## Description

> Care should be taken to avoid a data race here; if any subpasses access attachments with overlapping memory locations, and one of those accesses is a write, a subpass dependency needs to be included between them.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo.html#_description)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAttachmentDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescription.html), [VkRenderPassCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkSubpassDependency](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDependency.html), [VkSubpassDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescription.html), [vkCreateRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateRenderPass.html)
