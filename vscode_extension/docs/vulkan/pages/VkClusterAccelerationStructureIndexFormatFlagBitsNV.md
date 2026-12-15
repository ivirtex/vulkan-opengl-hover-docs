[**VkClusterAccelerationStructureIndexFormatFlagBitsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureIndexFormatFlagBitsNV.html) — Bits specifying the index type in the index buffer

Bits that **can** be set in [VkClusterAccelerationStructureBuildTriangleClusterInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureBuildTriangleClusterInfoNV.html)::`indexType`, [VkClusterAccelerationStructureBuildTriangleClusterInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureBuildTriangleClusterInfoNV.html)::`opacityMicromapIndexType`, [VkClusterAccelerationStructureBuildTriangleClusterTemplateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureBuildTriangleClusterTemplateInfoNV.html)::`indexType` and [VkClusterAccelerationStructureBuildTriangleClusterTemplateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureBuildTriangleClusterTemplateInfoNV.html)::`opacityMicromapIndexType` specifying the index type is one of:

```c
// Provided by VK_NV_cluster_acceleration_structure
typedef enum VkClusterAccelerationStructureIndexFormatFlagBitsNV {
    VK_CLUSTER_ACCELERATION_STRUCTURE_INDEX_FORMAT_8BIT_NV = 0x00000001,
    VK_CLUSTER_ACCELERATION_STRUCTURE_INDEX_FORMAT_16BIT_NV = 0x00000002,
    VK_CLUSTER_ACCELERATION_STRUCTURE_INDEX_FORMAT_32BIT_NV = 0x00000004,
} VkClusterAccelerationStructureIndexFormatFlagBitsNV;
```

## Description

- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_INDEX\_FORMAT\_8BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureIndexFormatFlagBitsNV.html) specifies that 8-bit indices will be used.
- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_INDEX\_FORMAT\_16BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureIndexFormatFlagBitsNV.html) specifies that 16-bit indices will be used.
- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_INDEX\_FORMAT\_32BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureIndexFormatFlagBitsNV.html) specifies that 32-bit indices will be used.

## See Also

[VK\_NV\_cluster\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cluster_acceleration_structure.html), [VkClusterAccelerationStructureIndexFormatFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureIndexFormatFlagsNV.html)
