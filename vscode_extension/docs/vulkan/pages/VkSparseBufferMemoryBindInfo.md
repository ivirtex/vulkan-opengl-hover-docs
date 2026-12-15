[**VkSparseBufferMemoryBindInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseBufferMemoryBindInfo.html) — Structure specifying a sparse buffer memory bind operation

Memory is bound to `VkBuffer` objects created with the [VK\_BUFFER\_CREATE\_SPARSE\_BINDING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html) flag using the following structure:

```c
// Provided by VK_VERSION_1_0
typedef struct VkSparseBufferMemoryBindInfo {
    VkBuffer buffer;
    uint32_t bindCount;
    const VkSparseMemoryBind* pBinds;
} VkSparseBufferMemoryBindInfo;
```

## Members

- `buffer` is the [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html) object to be bound.
- `bindCount` is the number of [VkSparseMemoryBind](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseMemoryBind.html) structures in the `pBinds` array.
- `pBinds` is a pointer to an array of [VkSparseMemoryBind](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseMemoryBind.html) structures.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkBindSparseInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindSparseInfo.html), [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html), [VkSparseMemoryBind](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseMemoryBind.html)
