[**VkMemoryUnmapFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryUnmapFlagBits.html) — Bitmask specifying additional parameters of a memory unmap

Bits which **can** be set in [VkMemoryUnmapInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryUnmapInfo.html)::`flags`, specifying additional properties of a memory unmap, are:

```c
// Provided by VK_VERSION_1_4
typedef enum VkMemoryUnmapFlagBits {
  // Provided by VK_EXT_map_memory_placed
    VK_MEMORY_UNMAP_RESERVE_BIT_EXT = 0x00000001,
} VkMemoryUnmapFlagBits;
```

```c
// Provided by VK_KHR_map_memory2
// Equivalent to VkMemoryUnmapFlagBits
typedef VkMemoryUnmapFlagBits VkMemoryUnmapFlagBitsKHR;
```

## Description

- [VK\_MEMORY\_UNMAP\_RESERVE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryUnmapFlagBitsKHR.html) requests that the virtual address range currently occupied by the memory map remain reserved after the [vkUnmapMemory2](https://docs.vulkan.org/refpages/latest/refpages/source/vkUnmapMemory2.html) call completes. Future system memory map operations or calls to [vkMapMemory](https://docs.vulkan.org/refpages/latest/refpages/source/vkMapMemory.html) or [vkMapMemory2](https://docs.vulkan.org/refpages/latest/refpages/source/vkMapMemory2.html) will not return addresses in that range unless the range has since been unreserved by the client or the mapping is explicitly placed in that range by calling [vkMapMemory2](https://docs.vulkan.org/refpages/latest/refpages/source/vkMapMemory2.html) with [VK\_MEMORY\_MAP\_PLACED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapFlagBits.html), or doing the system memory map equivalent. When [VK\_MEMORY\_UNMAP\_RESERVE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryUnmapFlagBitsKHR.html) is set, the memory unmap operation **may** fail, in which case the memory object will remain host mapped and [vkUnmapMemory2](https://docs.vulkan.org/refpages/latest/refpages/source/vkUnmapMemory2.html) will return [VK\_ERROR\_MEMORY\_MAP\_FAILED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

## See Also

[VK\_KHR\_map\_memory2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_map_memory2.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkMemoryUnmapFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryUnmapFlags.html)
