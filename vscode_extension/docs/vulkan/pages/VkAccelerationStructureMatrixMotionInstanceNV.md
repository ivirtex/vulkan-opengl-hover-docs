[**VkAccelerationStructureMatrixMotionInstanceNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMatrixMotionInstanceNV.html) — Structure specifying a single acceleration structure matrix motion instance for building into an acceleration structure geometry

An acceleration structure matrix motion instance is defined by the structure:

```c
// Provided by VK_NV_ray_tracing_motion_blur
typedef struct VkAccelerationStructureMatrixMotionInstanceNV {
    VkTransformMatrixKHR transformT0;
    VkTransformMatrixKHR transformT1;
    uint32_t instanceCustomIndex:24;
    uint32_t mask:8;
    uint32_t instanceShaderBindingTableRecordOffset:24;
    VkGeometryInstanceFlagsKHR flags:8;
    uint64_t accelerationStructureReference;
} VkAccelerationStructureMatrixMotionInstanceNV;
```

## Members

- `transformT0` is a [VkTransformMatrixKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTransformMatrixKHR.html) structure describing a transformation to be applied to the acceleration structure at time 0.
- `transformT1` is a [VkTransformMatrixKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTransformMatrixKHR.html) structure describing a transformation to be applied to the acceleration structure at time 1.
- `instanceCustomIndex` is a 24-bit application-specified index value accessible to ray shaders in the `InstanceCustomIndexKHR` built-in.
- `mask` is an 8-bit visibility mask for the geometry. The instance **may** only be hit if `Cull Mask & instance.mask != 0`
- `instanceShaderBindingTableRecordOffset` is a 24-bit offset used in calculating the hit shader binding table index.
- `flags` is an 8-bit mask of [VkGeometryInstanceFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsKHR.html) values to apply to this instance.
- `accelerationStructureReference` is either:

  - a device address containing the [acceleration structure device address](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#acceleration-structure-device-address) or the value obtained from [vkGetAccelerationStructureHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetAccelerationStructureHandleNV.html) (used by device operations which reference acceleration structures) or,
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

The transform for a matrix motion instance at a point in time is derived by component-wise linear interpolation of the two transforms. That is, for a `time` in \[0,1] the resulting transform is

`transformT0` × (1 - `time`) + `transformT1` × `time`

## See Also

[VK\_NV\_ray\_tracing\_motion\_blur](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing_motion_blur.html), [VkAccelerationStructureMotionInstanceDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInstanceDataNV.html), [VkGeometryInstanceFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagsKHR.html), [VkTransformMatrixKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTransformMatrixKHR.html)
