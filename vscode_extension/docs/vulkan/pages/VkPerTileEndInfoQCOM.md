[**VkPerTileEndInfoQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerTileEndInfoQCOM.html) — Structure specifying per-tile end information

The `VkPerTileEndInfoQCOM` structure is defined as:

```c
// Provided by VK_QCOM_tile_shading
typedef struct VkPerTileEndInfoQCOM {
    VkStructureType sType;
    const void* pNext;
} VkPerTileEndInfoQCOM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.

## See Also

[VK\_QCOM\_tile\_shading](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_tile_shading.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdEndPerTileExecutionQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndPerTileExecutionQCOM.html)
