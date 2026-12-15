[**VkPerTileBeginInfoQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerTileBeginInfoQCOM.html) — Structure specifying per-tile begin information

The `VkPerTileBeginInfoQCOM` structure is defined as:

```c
// Provided by VK_QCOM_tile_shading
typedef struct VkPerTileBeginInfoQCOM {
    VkStructureType sType;
    const void* pNext;
} VkPerTileBeginInfoQCOM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.

## See Also

[VK\_QCOM\_tile\_shading](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_tile_shading.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdBeginPerTileExecutionQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginPerTileExecutionQCOM.html)
