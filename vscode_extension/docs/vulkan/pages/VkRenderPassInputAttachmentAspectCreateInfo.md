[**VkRenderPassInputAttachmentAspectCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassInputAttachmentAspectCreateInfo.html) — Structure specifying, for a given subpass/input attachment pair, which aspect can: be read.

The `VkRenderPassInputAttachmentAspectCreateInfo` structure is defined as:

> This functionality is superseded by [Vulkan Version 1.2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.2). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-renderpass2) for more information.

```c
// Provided by VK_VERSION_1_1
typedef struct VkRenderPassInputAttachmentAspectCreateInfo {
    VkStructureType                            sType;
    const void*                                pNext;
    uint32_t                                   aspectReferenceCount;
    const VkInputAttachmentAspectReference*    pAspectReferences;
} VkRenderPassInputAttachmentAspectCreateInfo;
```

```c
// Provided by VK_KHR_maintenance2
// Equivalent to VkRenderPassInputAttachmentAspectCreateInfo
typedef VkRenderPassInputAttachmentAspectCreateInfo VkRenderPassInputAttachmentAspectCreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `aspectReferenceCount` is the number of elements in the `pAspectReferences` array.
- `pAspectReferences` is a pointer to an array of `aspectReferenceCount` [VkInputAttachmentAspectReference](https://docs.vulkan.org/refpages/latest/refpages/source/VkInputAttachmentAspectReference.html) structures containing a mask describing which aspect(s) **can** be accessed for a given input attachment within a given subpass.

## Description

To specify which aspects of an input attachment **can** be read, add a [VkRenderPassInputAttachmentAspectCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassInputAttachmentAspectCreateInfo.html) structure to the `pNext` chain of the [VkRenderPassCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo.html) structure:

An application **can** access any aspect of an input attachment that does not have a specified aspect mask in the `pAspectReferences` array. Otherwise, an application **must** not access aspect(s) of an input attachment other than those in its specified aspect mask.

## See Also

[VK\_KHR\_maintenance2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance2.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkInputAttachmentAspectReference](https://docs.vulkan.org/refpages/latest/refpages/source/VkInputAttachmentAspectReference.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
