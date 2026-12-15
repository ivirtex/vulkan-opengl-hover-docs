[**VkMemoryMetalHandlePropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMetalHandlePropertiesEXT.html) — Properties of External Memory Metal Handles

The `VkMemoryMetalHandlePropertiesEXT` structure returned is defined as:

```c
// Provided by VK_EXT_external_memory_metal
typedef struct VkMemoryMetalHandlePropertiesEXT {
    VkStructureType sType;
    void* pNext;
    uint32_t memoryTypeBits;
} VkMemoryMetalHandlePropertiesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `memoryTypeBits` is a bitmask containing one bit set for every memory type which the specified Metal handle **can** be imported as.

## See Also

[VK\_EXT\_external\_memory\_metal](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_external_memory_metal.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetMemoryMetalHandlePropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryMetalHandlePropertiesEXT.html)
