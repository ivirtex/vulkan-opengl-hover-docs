[**VkExportMetalIOSurfaceInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalIOSurfaceInfoEXT.html) — Structure that identifies a VkImage object and corresponding Metal IOSurfaceRef object

To export the Metal [IOSurfaceRef](https://docs.vulkan.org/refpages/latest/refpages/source/IOSurfaceRef.html) object underlying a [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html) object, include a `VkExportMetalIOSurfaceInfoEXT` structure in the `pNext` chain of the `pMetalObjectsInfo` parameter of a [vkExportMetalObjectsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkExportMetalObjectsEXT.html) call.

The `VkExportMetalIOSurfaceInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_metal_objects
typedef struct VkExportMetalIOSurfaceInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkImage image;
    IOSurfaceRef ioSurface;
} VkExportMetalIOSurfaceInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `image` is a [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html).
- `ioSurface` is the Metal [IOSurfaceRef](https://docs.vulkan.org/refpages/latest/refpages/source/IOSurfaceRef.html) object underlying the [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html) object in `image`. The implementation will return the [IOSurfaceRef](https://docs.vulkan.org/refpages/latest/refpages/source/IOSurfaceRef.html) in this member, or it will return `NULL` if no [IOSurfaceRef](https://docs.vulkan.org/refpages/latest/refpages/source/IOSurfaceRef.html) could be found underlying the [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html) object.

## See Also

[VK\_EXT\_metal\_objects](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_metal_objects.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
