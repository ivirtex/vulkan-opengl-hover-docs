[**VkExportMetalObjectsInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectsInfoEXT.html) — Base of structure chain identifying Vulkan objects and corresponding Metal objects

The `VkExportMetalObjectsInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_metal_objects
typedef struct VkExportMetalObjectsInfoEXT {
    VkStructureType sType;
    const void* pNext;
} VkExportMetalObjectsInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectsInfoEXT.html#_description)

## See Also

[VK\_EXT\_metal\_objects](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_metal_objects.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkExportMetalObjectsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkExportMetalObjectsEXT.html)
