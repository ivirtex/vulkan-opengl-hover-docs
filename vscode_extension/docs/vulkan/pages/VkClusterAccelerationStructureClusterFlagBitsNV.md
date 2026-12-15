[**VkClusterAccelerationStructureClusterFlagBitsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureClusterFlagBitsNV.html) — Bitmask specifying cluster acceleration structure flags

Bits which **can** be set in [VkClusterAccelerationStructureBuildTriangleClusterInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureBuildTriangleClusterInfoNV.html)::`clusterFlags`, specifying flags for clusters in an acceleration structure, are:

```c
// Provided by VK_NV_cluster_acceleration_structure
typedef enum VkClusterAccelerationStructureClusterFlagBitsNV {
    VK_CLUSTER_ACCELERATION_STRUCTURE_CLUSTER_ALLOW_DISABLE_OPACITY_MICROMAPS_NV = 0x00000001,
} VkClusterAccelerationStructureClusterFlagBitsNV;
```

## Description

- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_CLUSTER\_ALLOW\_DISABLE\_OPACITY\_MICROMAPS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureClusterFlagBitsNV.html) specifies that the specified cluster acceleration structure **may** be referenced in an instance with [VK\_GEOMETRY\_INSTANCE\_DISABLE\_OPACITY\_MICROMAPS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsNV.html) set.

## See Also

[VK\_NV\_cluster\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cluster_acceleration_structure.html), [VkClusterAccelerationStructureClusterFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureClusterFlagsNV.html)
