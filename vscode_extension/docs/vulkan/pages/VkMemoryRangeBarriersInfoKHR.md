[**VkMemoryRangeBarriersInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRangeBarriersInfoKHR.html) — Structure specifying memory range barriers

The `VkMemoryRangeBarriersInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_device_address_commands
typedef struct VkMemoryRangeBarriersInfoKHR {
    VkStructureType sType;
    const void* pNext;
    uint32_t memoryRangeBarrierCount;
    const VkMemoryRangeBarrierKHR* pMemoryRangeBarriers;
} VkMemoryRangeBarriersInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `memoryRangeBarrierCount` is the length of the `pMemoryRangeBarriers` array.
- `pMemoryRangeBarriers` is a pointer to an array of [VkMemoryRangeBarrierKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRangeBarrierKHR.html) structures defining memory dependencies between accesses to specified memory ranges.

## Description

When this structure is included in the `pNext` chain of [VkDependencyInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyInfo.html), it defines a set of [memory dependencies](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-memory), as well as [queue family ownership transfer operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-queue-transfers), for a specified set of memory ranges.

If this structure is not included in the `pNext` chain of [VkDependencyInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyInfo.html), it is equivalent to specifying it with a `memoryRangeBarrierCount` of 0.

Each member of `pMemoryRangeBarriers` defines a separate [memory dependency](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-memory).

## See Also

[VK\_KHR\_device\_address\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_address_commands.html), [VkMemoryRangeBarrierKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRangeBarrierKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
