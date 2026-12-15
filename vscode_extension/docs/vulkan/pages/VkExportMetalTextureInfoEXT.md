[**VkExportMetalTextureInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalTextureInfoEXT.html) — Structure that identifies a VkImage, VkImageView, or VkBufferView object and corresponding Metal MTLTexture object

To export a Metal `MTLTexture` object underlying a [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html), or [VkBufferView](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferView.html) object, include a `VkExportMetalTextureInfoEXT` structure in the `pNext` chain of the `pMetalObjectsInfo` parameter of a [vkExportMetalObjectsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkExportMetalObjectsEXT.html) call.

The `VkExportMetalTextureInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_metal_objects
typedef struct VkExportMetalTextureInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkImage image;
    VkImageView imageView;
    VkBufferView bufferView;
    VkImageAspectFlagBits plane;
    MTLTexture_id mtlTexture;
} VkExportMetalTextureInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `image` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) or a [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html).
- `imageView` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) or a [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html).
- `bufferView` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) or a [VkBufferView](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferView.html).
- `plane` specifies the plane of a multi-planar [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html) or [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html).
- `mtlTexture` is the Metal `id<MTLTexture>` object underlying the [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html), or [VkBufferView](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferView.html) object in `image`, `imageView`, or `bufferView`, respectively, at the plane indicated in `plane`. The implementation will return the `MTLTexture` in this member, or it will return `NULL` if no `MTLTexture` could be found underlying the [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html), or [VkBufferView](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferView.html) object, at the plane indicated in `plane`.

## See Also

[VK\_EXT\_metal\_objects](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_metal_objects.html), [VkBufferView](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferView.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkImageAspectFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html), [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
