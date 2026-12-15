[**VkMemoryMapFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapFlagBits.html) — Bitmask specifying additional parameters of a memory map

Bits which **can** be set in [vkMapMemory](https://docs.vulkan.org/refpages/latest/refpages/source/vkMapMemory.html)::`flags` and [VkMemoryMapInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapInfo.html)::`flags`, specifying additional properties of a memory map, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkMemoryMapFlagBits {
  // Provided by VK_EXT_map_memory_placed
    VK_MEMORY_MAP_PLACED_BIT_EXT = 0x00000001,
} VkMemoryMapFlagBits;
```

## Description

- [VK\_MEMORY\_MAP\_PLACED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapFlagBits.html) requests that the implementation place the memory map at the virtual address specified by the application via [VkMemoryMapPlacedInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapPlacedInfoEXT.html)::`pPlacedAddress`, replacing any existing mapping at that address. This flag **must** not be used with [vkMapMemory](https://docs.vulkan.org/refpages/latest/refpages/source/vkMapMemory.html) as there is no way to specify the placement address.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkMemoryMapFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapFlags.html)
