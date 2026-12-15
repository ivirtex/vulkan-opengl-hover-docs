[**VkSparseMemoryBindFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseMemoryBindFlagBits.html) — Bitmask specifying usage of a sparse memory binding operation

Bits which **can** be set in [VkSparseMemoryBind](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseMemoryBind.html)::`flags`, specifying usage of a sparse memory binding operation, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkSparseMemoryBindFlagBits {
    VK_SPARSE_MEMORY_BIND_METADATA_BIT = 0x00000001,
} VkSparseMemoryBindFlagBits;
```

## Description

- [VK\_SPARSE\_MEMORY\_BIND\_METADATA\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseMemoryBindFlagBits.html) specifies that the memory being bound is only for the metadata aspect.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkSparseMemoryBindFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseMemoryBindFlags.html)
