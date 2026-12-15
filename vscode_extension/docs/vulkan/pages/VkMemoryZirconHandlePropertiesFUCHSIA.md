[**VkMemoryZirconHandlePropertiesFUCHSIA**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryZirconHandlePropertiesFUCHSIA.html) — Structure specifying Zircon handle compatible external memory

The `VkMemoryZirconHandlePropertiesFUCHSIA` structure is defined as:

```c
// Provided by VK_FUCHSIA_external_memory
typedef struct VkMemoryZirconHandlePropertiesFUCHSIA {
    VkStructureType sType;
    void* pNext;
    uint32_t memoryTypeBits;
} VkMemoryZirconHandlePropertiesFUCHSIA;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `memoryTypeBits` is a bitmask containing one bit set for every memory type which the specified handle can be imported as.

## See Also

[VK\_FUCHSIA\_external\_memory](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FUCHSIA_external_memory.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetMemoryZirconHandlePropertiesFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryZirconHandlePropertiesFUCHSIA.html)
