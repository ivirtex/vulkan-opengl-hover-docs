[**VkDependencyInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyInfo.html) — Structure specifying dependency information for a synchronization command

The `VkDependencyInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_3
typedef struct VkDependencyInfo {
    VkStructureType sType;
    const void* pNext;
    VkDependencyFlags dependencyFlags;
    uint32_t memoryBarrierCount;
    const VkMemoryBarrier2* pMemoryBarriers;
    uint32_t bufferMemoryBarrierCount;
    const VkBufferMemoryBarrier2* pBufferMemoryBarriers;
    uint32_t imageMemoryBarrierCount;
    const VkImageMemoryBarrier2* pImageMemoryBarriers;
} VkDependencyInfo;
```

```c
// Provided by VK_KHR_synchronization2
// Equivalent to VkDependencyInfo
typedef VkDependencyInfo VkDependencyInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `dependencyFlags` is a bitmask of [VkDependencyFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyFlagBits.html) specifying how execution and memory dependencies are formed.
- `memoryBarrierCount` is the length of the `pMemoryBarriers` array.
- `pMemoryBarriers` is a pointer to an array of [VkMemoryBarrier2](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryBarrier2.html) structures defining memory dependencies between any memory accesses.
- `bufferMemoryBarrierCount` is the length of the `pBufferMemoryBarriers` array.
- `pBufferMemoryBarriers` is a pointer to an array of [VkBufferMemoryBarrier2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferMemoryBarrier2.html) structures defining memory dependencies between buffer ranges.
- `imageMemoryBarrierCount` is the length of the `pImageMemoryBarriers` array.
- `pImageMemoryBarriers` is a pointer to an array of [VkImageMemoryBarrier2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageMemoryBarrier2.html) structures defining memory dependencies between image subresources.

## Description

This structure defines a set of [memory dependencies](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-memory), as well as [queue family ownership transfer operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-queue-transfers) and [image layout transitions](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-image-layout-transitions).

Each member of `pMemoryBarriers`, `pBufferMemoryBarriers`, and `pImageMemoryBarriers` defines a separate [memory dependency](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-memory).

### Valid Usage

- For each element of `pMemoryBarriers`, the `sType` value of each structure in the `pNext` chain **must** be unique
- For each element of `pMemoryBarriers`, `pNext` **must** be either `NULL` or a pointer to a valid instance of [VkMemoryBarrierAccessFlags3KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryBarrierAccessFlags3KHR.html)
- If a [VkTensorDependencyInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDependencyInfoARM.html) structure is included in the `pNext` chain, a [VkTensorMemoryBarrierARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorMemoryBarrierARM.html) structure **must** not be included in the `pNext` chain
