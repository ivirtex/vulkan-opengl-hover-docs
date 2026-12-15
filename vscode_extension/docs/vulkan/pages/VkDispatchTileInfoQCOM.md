[**VkDispatchTileInfoQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchTileInfoQCOM.html) — Structure specifying dispatch tile info

The `VkDispatchTileInfoQCOM` structure is defined as:

```c
// Provided by VK_QCOM_tile_shading
typedef struct VkDispatchTileInfoQCOM {
    VkStructureType sType;
    const void* pNext;
} VkDispatchTileInfoQCOM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.

## See Also

[VK\_QCOM\_tile\_shading](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_tile_shading.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdDispatchTileQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchTileQCOM.html)
