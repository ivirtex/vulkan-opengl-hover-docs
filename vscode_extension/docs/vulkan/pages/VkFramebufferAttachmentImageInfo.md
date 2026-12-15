[**VkFramebufferAttachmentImageInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferAttachmentImageInfo.html) — Structure specifying parameters of an image that will be used with a framebuffer

The `VkFramebufferAttachmentImageInfo` structure is defined as:

> This functionality is superseded by [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-dynamicrendering) for more information.

```c
// Provided by VK_VERSION_1_2
typedef struct VkFramebufferAttachmentImageInfo {
    VkStructureType       sType;
    const void*           pNext;
    VkImageCreateFlags    flags;
    VkImageUsageFlags     usage;
    uint32_t              width;
    uint32_t              height;
    uint32_t              layerCount;
    uint32_t              viewFormatCount;
    const VkFormat*       pViewFormats;
} VkFramebufferAttachmentImageInfo;
```

```c
// Provided by VK_KHR_imageless_framebuffer
// Equivalent to VkFramebufferAttachmentImageInfo
typedef VkFramebufferAttachmentImageInfo VkFramebufferAttachmentImageInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkImageCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html), matching the value of [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`flags` used to create an image that will be used with this framebuffer.
- `usage` is a bitmask of [VkImageUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html), matching the value of [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`usage` used to create an image used with this framebuffer.
- `width` is the width of the image view used for rendering.
- `height` is the height of the image view used for rendering.
- `layerCount` is the number of array layers of the image view used for rendering.
- `viewFormatCount` is the number of entries in the `pViewFormats` array, matching the value of [VkImageFormatListCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatListCreateInfo.html)::`viewFormatCount` used to create an image used with this framebuffer.
- `pViewFormats` is a pointer to an array of [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) values specifying all of the formats which **can** be used when creating views of the image, matching the value of [VkImageFormatListCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatListCreateInfo.html)::`pViewFormats` used to create an image used with this framebuffer.

## Description

`flags` defines the [effective create flags](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-effective-flags) for the image. If the `pNext` chain includes a [VkImageCreateFlags2CreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlags2CreateInfoKHR.html) structure, `flags` is ignored, and the effective create flags are defined by [VkImageCreateFlags2CreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlags2CreateInfoKHR.html)::`flags`.

`usage` defines the [effective usage flags](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-effective-flags) for the image. If the `pNext` chain includes a [VkImageUsageFlags2CreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlags2CreateInfoKHR.html) structure, `usage` is ignored, and the effective usage flags are defined by [VkImageUsageFlags2CreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlags2CreateInfoKHR.html)::`flags`.

Images that **can** be used with the framebuffer when beginning a render pass, as specified by [VkRenderPassAttachmentBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassAttachmentBeginInfo.html), **must** be created with parameters that are identical to those specified here.

### Valid Usage

- If `viewFormatCount` is not 0, and the render pass is not being used with an external format resolve attachment, each element of `pViewFormats` **must** not be [VK\_FORMAT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)

## See Also

[VK\_KHR\_imageless\_framebuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_imageless_framebuffer.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkFramebufferAttachmentsCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferAttachmentsCreateInfo.html), [VkImageCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlags.html), [VkImageUsageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
