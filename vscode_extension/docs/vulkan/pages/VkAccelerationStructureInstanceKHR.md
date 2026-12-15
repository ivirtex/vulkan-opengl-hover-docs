[**VkAccelerationStructureInstanceKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureInstanceKHR.html) — Structure specifying a single acceleration structure instance for building into an acceleration structure geometry

*Acceleration structure instances* **can** be built into top-level acceleration structures. Each acceleration structure instance is a separate entry in the top-level acceleration structure which includes all the geometry of a bottom-level acceleration structure at a transformed location. Multiple instances **can** point to the same bottom level acceleration structure.

An acceleration structure instance is defined by the structure:

```c
// Provided by VK_KHR_acceleration_structure
typedef struct VkAccelerationStructureInstanceKHR {
    VkTransformMatrixKHR transform;
    uint32_t instanceCustomIndex:24;
    uint32_t mask:8;
    uint32_t instanceShaderBindingTableRecordOffset:24;
    VkGeometryInstanceFlagsKHR flags:8;
    uint64_t accelerationStructureReference;
} VkAccelerationStructureInstanceKHR;
```

```c
// Provided by VK_NV_ray_tracing
// Equivalent to VkAccelerationStructureInstanceKHR
typedef VkAccelerationStructureInstanceKHR VkAccelerationStructureInstanceNV;
```

## Members

- `transform` is a [VkTransformMatrixKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTransformMatrixKHR.html) structure describing a transformation to be applied to the acceleration structure.
- `instanceCustomIndex` is a 24-bit application-specified index value accessible to ray shaders in the `InstanceCustomIndexKHR` built-in.
- `mask` is an 8-bit visibility mask for the geometry. The instance **may** only be hit if `Cull Mask & instance.mask != 0`
- `instanceShaderBindingTableRecordOffset` is a 24-bit offset used in calculating the hit shader binding table index.
- `flags` is an 8-bit mask of [VkGeometryInstanceFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsKHR.html) values to apply to this instance.
- `accelerationStructureReference` is either :

  - a device address containing the [acceleration structure device address](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#acceleration-structure-device-address) or the value obtained from [vkGetAccelerationStructureHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetAccelerationStructureHandleNV.html) for a bottom level acceleration structure (used by device operations which reference acceleration structures) or,
  - a device address containing a bottom level cluster acceleration structure built using [vkCmdBuildClusterAccelerationStructureIndirectNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildClusterAccelerationStructureIndirectNV.html)
  - a device address of a mid level acceleration structure
  - a [VkAccelerationStructureKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureKHR.html) object (used by host operations which reference acceleration structures).

## Description

The C language specification does not define the ordering of bit-fields, but in practice, this structure produces the correct layout with existing compilers. The intended bit pattern is for the following:

- `instanceCustomIndex` and `mask` occupy the same memory as if a single `uint32_t` was specified in their place

  - `instanceCustomIndex` occupies the 24 least significant bits of that memory
  - `mask` occupies the 8 most significant bits of that memory
- `instanceShaderBindingTableRecordOffset` and `flags` occupy the same memory as if a single `uint32_t` was specified in their place

  - `instanceShaderBindingTableRecordOffset` occupies the 24 least significant bits of that memory
  - `flags` occupies the 8 most significant bits of that memory

If a compiler produces code that diverges from that pattern, applications **must** employ another method to set values according to the correct bit pattern.

### Valid Usage

- If `flags` includes [VK\_GEOMETRY\_INSTANCE\_FORCE\_OPACITY\_MICROMAP\_2\_STATE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsNV.html) or [VK\_GEOMETRY\_INSTANCE\_DISABLE\_OPACITY\_MICROMAPS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsNV.html), the [`VkPhysicalDeviceOpacityMicromapFeaturesKHR`::`micromap`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-micromap) or [`VkPhysicalDeviceOpacityMicromapFeaturesEXT`::`micromap`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-micromapEXT) feature **must** be enabled
- If `flags` includes [VK\_GEOMETRY\_INSTANCE\_DISABLE\_OPACITY\_MICROMAPS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsNV.html), the `flags` used to build the acceleration structure referenced by `accelerationStructureReference` **must** have included [VK\_BUILD\_ACCELERATION\_STRUCTURE\_ALLOW\_DISABLE\_OPACITY\_MICROMAPS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html)
- If `accelerationStructureReference` is the device address of a mid level acceleration structure, the [`VkPhysicalDeviceMultiLevelAccelerationStructureFeaturesAMDX`::`multiLevelAccelerationStructure`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-multiLevelAccelerationStructure) feature **must** be enabled

## See Also

[VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html), [VkAccelerationStructureMotionInstanceDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInstanceDataNV.html), [VkGeometryInstanceFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagsKHR.html), [VkTransformMatrixKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTransformMatrixKHR.html)
