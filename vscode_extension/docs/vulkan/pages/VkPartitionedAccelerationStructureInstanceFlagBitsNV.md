[**VkPartitionedAccelerationStructureInstanceFlagBitsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureInstanceFlagBitsNV.html) — Bitmask specifying flags for PTLAS instances

Bits which **can** be set in [VkPartitionedAccelerationStructureWriteInstanceDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureWriteInstanceDataNV.html)::`instanceFlags`, specifying flags for instances, are:

```c
// Provided by VK_NV_partitioned_acceleration_structure
typedef enum VkPartitionedAccelerationStructureInstanceFlagBitsNV {
    VK_PARTITIONED_ACCELERATION_STRUCTURE_INSTANCE_FLAG_TRIANGLE_FACING_CULL_DISABLE_BIT_NV = 0x00000001,
    VK_PARTITIONED_ACCELERATION_STRUCTURE_INSTANCE_FLAG_TRIANGLE_FLIP_FACING_BIT_NV = 0x00000002,
    VK_PARTITIONED_ACCELERATION_STRUCTURE_INSTANCE_FLAG_FORCE_OPAQUE_BIT_NV = 0x00000004,
    VK_PARTITIONED_ACCELERATION_STRUCTURE_INSTANCE_FLAG_FORCE_NO_OPAQUE_BIT_NV = 0x00000008,
    VK_PARTITIONED_ACCELERATION_STRUCTURE_INSTANCE_FLAG_ENABLE_EXPLICIT_BOUNDING_BOX_NV = 0x00000010,
} VkPartitionedAccelerationStructureInstanceFlagBitsNV;
```

## Description

- [VK\_PARTITIONED\_ACCELERATION\_STRUCTURE\_INSTANCE\_FLAG\_TRIANGLE\_FACING\_CULL\_DISABLE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureInstanceFlagBitsNV.html) disables face culling for this instance.
- [VK\_PARTITIONED\_ACCELERATION\_STRUCTURE\_INSTANCE\_FLAG\_TRIANGLE\_FLIP\_FACING\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureInstanceFlagBitsNV.html) specifies that the [facing determination](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#ray-traversal-culling-face) for geometry in this instance is inverted.
- [VK\_PARTITIONED\_ACCELERATION\_STRUCTURE\_INSTANCE\_FLAG\_FORCE\_OPAQUE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureInstanceFlagBitsNV.html) causes this instance to act as though [VK\_GEOMETRY\_OPAQUE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryFlagBitsNV.html) were specified on all geometries referenced by this instance.
- [VK\_PARTITIONED\_ACCELERATION\_STRUCTURE\_INSTANCE\_FLAG\_FORCE\_NO\_OPAQUE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureInstanceFlagBitsNV.html) causes this instance to act as though [VK\_GEOMETRY\_OPAQUE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryFlagBitsNV.html) were not specified on all geometries referenced by this instance.
- [VK\_PARTITIONED\_ACCELERATION\_STRUCTURE\_INSTANCE\_FLAG\_ENABLE\_EXPLICIT\_BOUNDING\_BOX\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureInstanceFlagBitsNV.html) enables use of an explicit bounding box for this instance.

## See Also

[VK\_NV\_partitioned\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_partitioned_acceleration_structure.html), [VkPartitionedAccelerationStructureInstanceFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureInstanceFlagsNV.html)
