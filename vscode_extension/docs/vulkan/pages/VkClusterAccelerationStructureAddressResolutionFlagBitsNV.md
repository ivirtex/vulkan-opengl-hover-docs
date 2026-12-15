[**VkClusterAccelerationStructureAddressResolutionFlagBitsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureAddressResolutionFlagBitsNV.html) — Bitmask specifying address resolution flags in cluster acceleration structure

Bits which **can** be set in [VkClusterAccelerationStructureCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html)::`addressResolutionFlags`, specifying how the device addresses in [VkClusterAccelerationStructureCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html) are interpreted, are:

```c
// Provided by VK_NV_cluster_acceleration_structure
typedef enum VkClusterAccelerationStructureAddressResolutionFlagBitsNV {
    VK_CLUSTER_ACCELERATION_STRUCTURE_ADDRESS_RESOLUTION_NONE_NV = 0,
    VK_CLUSTER_ACCELERATION_STRUCTURE_ADDRESS_RESOLUTION_INDIRECTED_DST_IMPLICIT_DATA_BIT_NV = 0x00000001,
    VK_CLUSTER_ACCELERATION_STRUCTURE_ADDRESS_RESOLUTION_INDIRECTED_SCRATCH_DATA_BIT_NV = 0x00000002,
    VK_CLUSTER_ACCELERATION_STRUCTURE_ADDRESS_RESOLUTION_INDIRECTED_DST_ADDRESS_ARRAY_BIT_NV = 0x00000004,
    VK_CLUSTER_ACCELERATION_STRUCTURE_ADDRESS_RESOLUTION_INDIRECTED_DST_SIZES_ARRAY_BIT_NV = 0x00000008,
    VK_CLUSTER_ACCELERATION_STRUCTURE_ADDRESS_RESOLUTION_INDIRECTED_SRC_INFOS_ARRAY_BIT_NV = 0x00000010,
    VK_CLUSTER_ACCELERATION_STRUCTURE_ADDRESS_RESOLUTION_INDIRECTED_SRC_INFOS_COUNT_BIT_NV = 0x00000020,
} VkClusterAccelerationStructureAddressResolutionFlagBitsNV;
```

## Description

- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_ADDRESS\_RESOLUTION\_NONE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureAddressResolutionFlagBitsNV.html) specifies that no address resolution flags are provided.
- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_ADDRESS\_RESOLUTION\_INDIRECTED\_DST\_IMPLICIT\_DATA\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureAddressResolutionFlagBitsNV.html) specifies another level of indirection when reading [VkClusterAccelerationStructureCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html)::`dstImplicitData`.
- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_ADDRESS\_RESOLUTION\_INDIRECTED\_SCRATCH\_DATA\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureAddressResolutionFlagBitsNV.html) specifies another level of indirection when reading [VkClusterAccelerationStructureCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html)::`scratchData`.
- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_ADDRESS\_RESOLUTION\_INDIRECTED\_DST\_ADDRESS\_ARRAY\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureAddressResolutionFlagBitsNV.html) specifies another level of indirection when reading [VkClusterAccelerationStructureCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html)::`dstAddressesArray`.
- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_ADDRESS\_RESOLUTION\_INDIRECTED\_DST\_SIZES\_ARRAY\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureAddressResolutionFlagBitsNV.html) specifies another level of indirection when reading [VkClusterAccelerationStructureCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html)::`dstSizesArray`.
- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_ADDRESS\_RESOLUTION\_INDIRECTED\_SRC\_INFOS\_ARRAY\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureAddressResolutionFlagBitsNV.html) specifies another level of indirection when reading [VkClusterAccelerationStructureCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html)::`srcInfosArray`.
- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_ADDRESS\_RESOLUTION\_INDIRECTED\_SRC\_INFOS\_COUNT\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureAddressResolutionFlagBitsNV.html) specifies another level of indirection when reading [VkClusterAccelerationStructureCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html)::`srcInfosCount`.

## See Also

[VK\_NV\_cluster\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cluster_acceleration_structure.html), [VkClusterAccelerationStructureAddressResolutionFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureAddressResolutionFlagsNV.html)
