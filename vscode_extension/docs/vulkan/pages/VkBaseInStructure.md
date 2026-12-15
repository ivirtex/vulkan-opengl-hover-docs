[**VkBaseInStructure**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBaseInStructure.html) — Base structure for a read-only pointer chain

The `VkBaseInStructure` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkBaseInStructure {
    VkStructureType sType;
    const struct VkBaseInStructure* pNext;
} VkBaseInStructure;
```

## Members

- `sType` is the structure type of the structure being iterated through.
- `pNext` is `NULL` or a pointer to the next structure in a structure chain.

## Description

`VkBaseInStructure` can be used to facilitate iterating through a read-only structure pointer chain.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkBaseInStructure](https://docs.vulkan.org/refpages/latest/refpages/source/VkBaseInStructure.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
