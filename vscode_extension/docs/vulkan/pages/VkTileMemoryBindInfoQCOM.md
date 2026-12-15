[**VkTileMemoryBindInfoQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkTileMemoryBindInfoQCOM.html) — Structure specifying tile memory to bind

The `VkTileMemoryBindInfoQCOM` structure is defined as:

```c
// Provided by VK_QCOM_tile_memory_heap
typedef struct VkTileMemoryBindInfoQCOM {
    VkStructureType sType;
    const void* pNext;
    VkDeviceMemory memory;
} VkTileMemoryBindInfoQCOM;
```

## Members

- `memory` is the tile memory object to be bound.

## Description

`memory` is used to bind this memory object to tile memory for all subsequent commands in the `commandBuffer`. Tile memory contents for ranges in the heap outside the bound `memory` are discarded and become [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) for the [active *tile memory scope*](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-tile-heaps) if an action command is executed.

For secondary command buffers executing within a render pass instance, the active bound tile memory object is provided with this structure included in the `pNext` chain of `VkCommandBufferInheritanceInfo`.

If this structure was not specified since recording started for `commandBuffer`, no tile memory is bound to the command buffer and all contents become [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) for the *tile memory scope* if an action command is executed.

### Valid Usage

- `memory` **must** have been allocated from a [VkMemoryHeap](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeap.html) with the [VK\_MEMORY\_HEAP\_TILE\_MEMORY\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlagBits.html) property

## See Also

[VK\_QCOM\_tile\_memory\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_tile_memory_heap.html), [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdBindTileMemoryQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindTileMemoryQCOM.html)
