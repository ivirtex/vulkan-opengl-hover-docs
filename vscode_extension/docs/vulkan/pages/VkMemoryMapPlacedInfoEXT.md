[**VkMemoryMapPlacedInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapPlacedInfoEXT.html) — Structure containing memory map placement parameters

If [VK\_MEMORY\_MAP\_PLACED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapFlagBits.html) is set in `VkMemoryMapInfo`::`flags` and the `pNext` chain of [VkMemoryMapInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapInfo.html) includes a `VkMemoryMapPlacedInfoEXT` structure, then that structure specifies the placement address of the memory map. The implementation will place the memory map at the specified address, replacing any existing maps in the specified memory range. Replacing memory maps in this way does not implicitly unmap Vulkan memory objects. Instead, the application **must** ensure no other Vulkan memory objects are mapped anywhere in the specified virtual address range. If successful, `ppData` will be set to the same value as `VkMemoryMapPlacedInfoEXT`::`pPlacedAddress` and `vkMapMemory2` will return [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html). If it cannot place the map at the requested address for any reason, the memory object is left unmapped and `vkMapMemory2` will return [VK\_ERROR\_MEMORY\_MAP\_FAILED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

The `VkMemoryMapPlacedInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_map_memory_placed
typedef struct VkMemoryMapPlacedInfoEXT {
    VkStructureType sType;
    const void* pNext;
    void* pPlacedAddress;
} VkMemoryMapPlacedInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `pPlacedAddress` is the virtual address at which to place the address. If `VkMemoryMapInfo`::`flags` does not contain [VK\_MEMORY\_MAP\_PLACED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapFlagBits.html), this value is ignored.

### Valid Usage

- `pPlacedAddress` **must** be aligned to an integer multiple of `VkPhysicalDeviceMapMemoryPlacedPropertiesEXT`::`minPlacedMemoryMapAlignment`
- The address range specified by `pPlacedAddress` and `VkMemoryMapInfo`::`size` **must** not overlap any existing Vulkan memory object mapping

## See Also

[VK\_EXT\_map\_memory\_placed](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_map_memory_placed.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
