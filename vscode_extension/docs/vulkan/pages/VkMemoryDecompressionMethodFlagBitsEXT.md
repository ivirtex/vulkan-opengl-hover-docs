[**VkMemoryDecompressionMethodFlagBitsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryDecompressionMethodFlagBitsEXT.html) — List the supported memory decompression methods

Bits which **can** be set in `VkDecompressMemoryRegionEXT`::`decompressionMethod` or `VkDecompressMemoryRegionNV`::`decompressionMethod` specifying the decompression method to select, or returned in `VkPhysicalDeviceMemoryDecompressionPropertiesEXT`::`decompressionMethods` specifying the available decompression methods are:

```c
// Provided by VK_EXT_memory_decompression
// Flag bits for VkMemoryDecompressionMethodFlagBitsEXT
typedef VkFlags64 VkMemoryDecompressionMethodFlagBitsEXT;
static const VkMemoryDecompressionMethodFlagBitsEXT VK_MEMORY_DECOMPRESSION_METHOD_GDEFLATE_1_0_BIT_EXT = 0x00000001ULL;
static const VkMemoryDecompressionMethodFlagBitsEXT VK_MEMORY_DECOMPRESSION_METHOD_GDEFLATE_1_0_BIT_NV = 0x00000001ULL;
```

```c
// Provided by VK_NV_memory_decompression
// Equivalent to VkMemoryDecompressionMethodFlagBitsEXT
typedef VkMemoryDecompressionMethodFlagBitsEXT VkMemoryDecompressionMethodFlagBitsNV;
```

## Description

- [VK\_MEMORY\_DECOMPRESSION\_METHOD\_GDEFLATE\_1\_0\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryDecompressionMethodFlagBitsNV.html) specifies that the GDeflate 1.0 algorithm is used to decompress data.

## See Also

[VK\_EXT\_memory\_decompression](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_memory_decompression.html), [VK\_NV\_memory\_decompression](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_memory_decompression.html), [VkMemoryDecompressionMethodFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryDecompressionMethodFlagsEXT.html)
