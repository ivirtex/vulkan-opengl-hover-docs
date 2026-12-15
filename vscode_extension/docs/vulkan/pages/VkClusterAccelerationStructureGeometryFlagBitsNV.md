[**VkClusterAccelerationStructureGeometryFlagBitsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureGeometryFlagBitsNV.html) — Bitmask specifying geometry flags for cluster acceleration structure

Bits which **can** be set in [VkClusterAccelerationStructureGeometryIndexAndGeometryFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureGeometryIndexAndGeometryFlagsNV.html)::`geometryFlags`, specifying geometry flags for cluster acceleration structure, are:

```c
// Provided by VK_NV_cluster_acceleration_structure
typedef enum VkClusterAccelerationStructureGeometryFlagBitsNV {
    VK_CLUSTER_ACCELERATION_STRUCTURE_GEOMETRY_CULL_DISABLE_BIT_NV = 0x00000001,
    VK_CLUSTER_ACCELERATION_STRUCTURE_GEOMETRY_NO_DUPLICATE_ANYHIT_INVOCATION_BIT_NV = 0x00000002,
    VK_CLUSTER_ACCELERATION_STRUCTURE_GEOMETRY_OPAQUE_BIT_NV = 0x00000004,
} VkClusterAccelerationStructureGeometryFlagBitsNV;
```

## Description

- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_GEOMETRY\_CULL\_DISABLE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureGeometryFlagBitsNV.html) disables face culling for this geometry.
- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_GEOMETRY\_NO\_DUPLICATE\_ANYHIT\_INVOCATION\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureGeometryFlagBitsNV.html) specifies that the implementation **must** only call the any-hit shader a single time for each primitive in this geometry. If this bit is absent an implementation **may** invoke the any-hit shader more than once for this geometry.
- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_GEOMETRY\_OPAQUE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureGeometryFlagBitsNV.html) specifies that this geometry does not invoke the any-hit shaders even if present in a hit group.

## See Also

[VK\_NV\_cluster\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cluster_acceleration_structure.html), [VkClusterAccelerationStructureGeometryFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureGeometryFlagsNV.html)
