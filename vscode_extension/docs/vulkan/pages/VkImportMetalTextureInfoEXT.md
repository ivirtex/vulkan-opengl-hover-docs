[**VkImportMetalTextureInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportMetalTextureInfoEXT.html) — Structure that identifies Metal MTLTexture objects to use when creating a VkImage.

To import one or more existing Metal `MTLTexture` objects to underlie a [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html) object, include one or more `VkImportMetalTextureInfoEXT` structures in the `pNext` chain of the [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) structure in a [vkCreateImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateImage.html) command.

The `VkImportMetalTextureInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_metal_objects
typedef struct VkImportMetalTextureInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkImageAspectFlagBits plane;
    MTLTexture_id mtlTexture;
} VkImportMetalTextureInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `plane` specifies the plane of the [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html) that the `id<MTLTexture>` object should be attached to.
- `mtlTexture` is the Metal `id<MTLTexture>` object that is to underlie the [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html) plane.

## Description

The `pNext` chain **must** include one `VkImportMetalTextureInfoEXT` structure for each plane in the [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html). The application **must** ensure that the configuration of the Metal `id<MTLTexture>` objects is compatible with the configuration of the [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html). Failure to do so results in undefined behavior.

> Due to `id<MTLTexture>` already being backed by memory, images created with `VkImportMetalTextureInfoEXT` in the `pNext` of the [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) will be treated as bound to a VkDeviceMemory.

## See Also

[VK\_EXT\_metal\_objects](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_metal_objects.html), [VkImageAspectFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
