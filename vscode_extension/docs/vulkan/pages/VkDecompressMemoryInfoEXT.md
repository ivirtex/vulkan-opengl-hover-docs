[**VkDecompressMemoryInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDecompressMemoryInfoEXT.html) — Structure specifying decompression memory info

The `VkDecompressMemoryInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_memory_decompression
typedef struct VkDecompressMemoryInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkMemoryDecompressionMethodFlagsEXT decompressionMethod;
    uint32_t regionCount;
    const VkDecompressMemoryRegionEXT* pRegions;
} VkDecompressMemoryInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `decompressionMethod` is a bitmask of [VkMemoryDecompressionMethodFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryDecompressionMethodFlagBitsEXT.html) with a single bit set specifying the method used to decompress data.
- `regionCount` is the number of regions to decompress.
- `pRegions` is a pointer to an array of [VkDecompressMemoryRegionEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDecompressMemoryRegionEXT.html) structures specifying the regions to decompress.

## Description

Each memory region specified in `pRegions` is decompressed from the source to the destination address based on the decompression method specified in `decompressionMethod`. If any of the specified source and destination regions overlap in memory, then the results of decompression are undefined.

### Valid Usage

- The `decompressionMethod` **must** have a single bit set
- If `decompressionMethod` is [VK\_MEMORY\_DECOMPRESSION\_METHOD\_GDEFLATE\_1\_0\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryDecompressionMethodFlagBitsNV.html), then for each element of `pRegions`, `decompressedSize` **must** be less than or equal to 65536 bytes
- `decompressionMethod` **must** be a valid bit specified in `VkPhysicalDeviceMemoryDecompressionPropertiesEXT`::`decompressionMethods`

## See Also

[VK\_EXT\_memory\_decompression](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_memory_decompression.html), [VkDecompressMemoryRegionEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDecompressMemoryRegionEXT.html), [VkMemoryDecompressionMethodFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryDecompressionMethodFlagsEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdDecompressMemoryEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDecompressMemoryEXT.html)
