[**VkMemoryMapInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapInfo.html) — Structure containing parameters of a memory map operation

The `VkMemoryMapInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_4
typedef struct VkMemoryMapInfo {
    VkStructureType sType;
    const void* pNext;
    VkMemoryMapFlags flags;
    VkDeviceMemory memory;
    VkDeviceSize offset;
    VkDeviceSize size;
} VkMemoryMapInfo;
```

```c
// Provided by VK_KHR_map_memory2
// Equivalent to VkMemoryMapInfo
typedef VkMemoryMapInfo VkMemoryMapInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkMemoryMapFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapFlagBits.html) specifying additional parameters of the memory map operation.
- `memory` is the [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) object to be mapped.
- `offset` is a zero-based byte offset from the beginning of the memory object.
- `size` is the size of the memory range to map, or [VK\_WHOLE\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_WHOLE_SIZE.html) to map from `offset` to the end of the allocation.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapInfo.html#_description)

### Host Synchronization

- Host access to `memory` **must** be externally synchronized

## See Also

[VK\_KHR\_map\_memory2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_map_memory2.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkMemoryMapFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkMapMemory2](https://docs.vulkan.org/refpages/latest/refpages/source/vkMapMemory2.html), [vkMapMemory2](https://docs.vulkan.org/refpages/latest/refpages/source/vkMapMemory2.html)
