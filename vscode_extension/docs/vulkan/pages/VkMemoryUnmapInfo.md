[**VkMemoryUnmapInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryUnmapInfo.html) — Structure containing parameters of a memory unmap operation

The `VkMemoryUnmapInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_4
typedef struct VkMemoryUnmapInfo {
    VkStructureType sType;
    const void* pNext;
    VkMemoryUnmapFlags flags;
    VkDeviceMemory memory;
} VkMemoryUnmapInfo;
```

```c
// Provided by VK_KHR_map_memory2
// Equivalent to VkMemoryUnmapInfo
typedef VkMemoryUnmapInfo VkMemoryUnmapInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkMemoryUnmapFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryUnmapFlagBits.html) specifying additional parameters of the memory unmap operation.
- `memory` is the [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) object to be unmapped.

### Valid Usage

- `memory` **must** be currently host mapped
- If [VK\_MEMORY\_UNMAP\_RESERVE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryUnmapFlagBitsKHR.html) is set in `flags`, the [`memoryUnmapReserve`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-memoryUnmapReserve) feature **must** be enabled
- If [VK\_MEMORY\_UNMAP\_RESERVE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryUnmapFlagBitsKHR.html) is set in `flags`, the memory object **must** not have been imported from a handle type of [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_HOST\_ALLOCATION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html) or [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_HOST\_MAPPED\_FOREIGN\_MEMORY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html)

### Host Synchronization

- Host access to `memory` **must** be externally synchronized

## See Also

[VK\_KHR\_map\_memory2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_map_memory2.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html), [VkMemoryUnmapFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryUnmapFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkUnmapMemory2](https://docs.vulkan.org/refpages/latest/refpages/source/vkUnmapMemory2.html), [vkUnmapMemory2](https://docs.vulkan.org/refpages/latest/refpages/source/vkUnmapMemory2.html)
