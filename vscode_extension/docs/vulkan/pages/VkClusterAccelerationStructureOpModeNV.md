[**VkClusterAccelerationStructureOpModeNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpModeNV.html) — Enum providing the mode of operation

Values which **can** be set in [VkClusterAccelerationStructureOpModeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpModeNV.html) are:

```c
// Provided by VK_NV_cluster_acceleration_structure
typedef enum VkClusterAccelerationStructureOpModeNV {
    VK_CLUSTER_ACCELERATION_STRUCTURE_OP_MODE_IMPLICIT_DESTINATIONS_NV = 0,
    VK_CLUSTER_ACCELERATION_STRUCTURE_OP_MODE_EXPLICIT_DESTINATIONS_NV = 1,
    VK_CLUSTER_ACCELERATION_STRUCTURE_OP_MODE_COMPUTE_SIZES_NV = 2,
} VkClusterAccelerationStructureOpModeNV;
```

## Description

- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_MODE\_IMPLICIT\_DESTINATIONS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpModeNV.html) specifies that the build or move operation will implicitly distribute built or compacted cluster acceleration structures starting at the address provided in [VkClusterAccelerationStructureCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html)::`dstImplicitData`. If a move operation is being performed, the acceleration structures will be tightly compacted.
- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_MODE\_EXPLICIT\_DESTINATIONS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpModeNV.html) specifies that the build or move operation will explicitly write built or compacted cluster acceleration structures in the array of addresses provided in [VkClusterAccelerationStructureCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html)::`dstAddressesArray`.
- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_MODE\_COMPUTE\_SIZES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpModeNV.html) specifies that computed cluster acceleration structure sizes will be written to [VkClusterAccelerationStructureCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html)::`dstSizesArray`.

## See Also

[VK\_NV\_cluster\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cluster_acceleration_structure.html), [VkClusterAccelerationStructureInputInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInputInfoNV.html)
