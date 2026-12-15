[**VkMetalSurfaceCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMetalSurfaceCreateInfoEXT.html) — Structure specifying parameters of a newly created Metal surface object

The [VkMetalSurfaceCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMetalSurfaceCreateInfoEXT.html) structure is defined as:

```c
// Provided by VK_EXT_metal_surface
typedef struct VkMetalSurfaceCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkMetalSurfaceCreateFlagsEXT flags;
    CAMetalLayer* pLayer;
} VkMetalSurfaceCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `pLayer` is a reference to a [CAMetalLayer](https://docs.vulkan.org/refpages/latest/refpages/source/CAMetalLayer.html) object representing a renderable surface.

## See Also

[VK\_EXT\_metal\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_metal_surface.html), [VkMetalSurfaceCreateFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMetalSurfaceCreateFlagsEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateMetalSurfaceEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateMetalSurfaceEXT.html)
