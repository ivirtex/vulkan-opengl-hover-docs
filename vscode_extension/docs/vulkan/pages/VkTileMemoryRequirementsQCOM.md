[**VkTileMemoryRequirementsQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkTileMemoryRequirementsQCOM.html) — Structure specifying tile memory requirements

To determine the tile memory allocation requirements of a buffer or image resource, add a `VkTileMemoryRequirementsQCOM` structure to the `pNext` chain of the `VkMemoryRequirements2` structure passed as the `pMemoryRequirements` parameter of [vkGetBufferMemoryRequirements2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferMemoryRequirements2.html) or [vkGetImageMemoryRequirements2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageMemoryRequirements2.html), respectively. The `VkTileMemoryRequirementsQCOM` structure is defined as:

```c
// Provided by VK_QCOM_tile_memory_heap
typedef struct VkTileMemoryRequirementsQCOM {
    VkStructureType sType;
    void* pNext;
    VkDeviceSize size;
    VkDeviceSize alignment;
} VkTileMemoryRequirementsQCOM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `size` is the size, in bytes, of the tile memory allocation required for the resource.
- `alignment` is the alignment, in bytes, of the offset within the tile memory allocation required for the resource.

## Description

The `size` and `alignment` **must** be used when the resource is bound to a [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) object that was allocated from a [VkMemoryType](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryType.html) that has a `heapIndex` that corresponds to a [VkMemoryHeap](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeap.html) with the [VK\_MEMORY\_HEAP\_TILE\_MEMORY\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlagBits.html) property.

If the resource cannot be bound to tile memory, then `size` and `alignment` are filled with zero by the implementation.

## See Also

[VK\_QCOM\_tile\_memory\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_tile_memory_heap.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
