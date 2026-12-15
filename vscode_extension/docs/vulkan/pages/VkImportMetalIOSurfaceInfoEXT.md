[**VkImportMetalIOSurfaceInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportMetalIOSurfaceInfoEXT.html) — Structure that identifies a VkImage object and corresponding Metal IOSurfaceRef object to use.

To import, or create, a Metal [IOSurfaceRef](https://docs.vulkan.org/refpages/latest/refpages/source/IOSurfaceRef.html) object to underlie a [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html) object, include a `VkImportMetalIOSurfaceInfoEXT` structure in the `pNext` chain of the [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) structure in a [vkCreateImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateImage.html) command.

The `VkImportMetalIOSurfaceInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_metal_objects
typedef struct VkImportMetalIOSurfaceInfoEXT {
    VkStructureType sType;
    const void* pNext;
    IOSurfaceRef ioSurface;
} VkImportMetalIOSurfaceInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `ioSurface` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) or the Metal [IOSurfaceRef](https://docs.vulkan.org/refpages/latest/refpages/source/IOSurfaceRef.html) object that is to underlie the [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html).

## Description

If `ioSurface` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), it will be used to underlie the [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html). If `ioSurface` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), the implementation will create a new `IOSurface` to underlie the [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html).

If provided, the application **must** ensure that the configuration of the [IOSurfaceRef](https://docs.vulkan.org/refpages/latest/refpages/source/IOSurfaceRef.html) object is compatible with the configuration of the [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html). Failure to do so results in undefined behavior.

## See Also

[VK\_EXT\_metal\_objects](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_metal_objects.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
