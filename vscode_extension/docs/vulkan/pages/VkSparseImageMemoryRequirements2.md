[**VkSparseImageMemoryRequirements2**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageMemoryRequirements2.html) — (None)

The `VkSparseImageMemoryRequirements2` structure is defined as:

```c
// Provided by VK_VERSION_1_1
typedef struct VkSparseImageMemoryRequirements2 {
    VkStructureType sType;
    void* pNext;
    VkSparseImageMemoryRequirements memoryRequirements;
} VkSparseImageMemoryRequirements2;
```

```c
// Provided by VK_KHR_get_memory_requirements2
// Equivalent to VkSparseImageMemoryRequirements2
typedef VkSparseImageMemoryRequirements2 VkSparseImageMemoryRequirements2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `memoryRequirements` is a [VkSparseImageMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageMemoryRequirements.html) structure describing the memory requirements of the sparse image.

## See Also

[VK\_KHR\_get\_memory\_requirements2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_get_memory_requirements2.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkSparseImageMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageMemoryRequirements.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetDeviceImageSparseMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceImageSparseMemoryRequirements.html), [vkGetDeviceImageSparseMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceImageSparseMemoryRequirements.html), [vkGetImageSparseMemoryRequirements2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSparseMemoryRequirements2.html), [vkGetImageSparseMemoryRequirements2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSparseMemoryRequirements2.html)
