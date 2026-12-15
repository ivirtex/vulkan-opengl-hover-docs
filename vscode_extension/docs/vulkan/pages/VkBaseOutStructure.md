[**VkBaseOutStructure**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBaseOutStructure.html) — Base structure for a read-only pointer chain

The `VkBaseOutStructure` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkBaseOutStructure {
    VkStructureType sType;
    struct VkBaseOutStructure* pNext;
} VkBaseOutStructure;
```

## Members

- `sType` is the structure type of the structure being iterated through.
- `pNext` is `NULL` or a pointer to the next structure in a structure chain.

## Description

`VkBaseOutStructure` can be used to facilitate iterating through a structure pointer chain that returns data back to the application.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkBaseOutStructure](https://docs.vulkan.org/refpages/latest/refpages/source/VkBaseOutStructure.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetPhysicalDeviceQueueFamilyDataGraphEngineOperationPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceQueueFamilyDataGraphEngineOperationPropertiesARM.html), [vkGetPipelinePropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPipelinePropertiesEXT.html)
