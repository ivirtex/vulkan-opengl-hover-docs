[**VkAccelerationStructureMotionInstanceTypeNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInstanceTypeNV.html) — Enum specifying a type of acceleration structure motion instance data for building into an acceleration structure geometry

The [VkAccelerationStructureMotionInstanceTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInstanceTypeNV.html) enumeration is defined as:

```c
// Provided by VK_NV_ray_tracing_motion_blur
typedef enum VkAccelerationStructureMotionInstanceTypeNV {
    VK_ACCELERATION_STRUCTURE_MOTION_INSTANCE_TYPE_STATIC_NV = 0,
    VK_ACCELERATION_STRUCTURE_MOTION_INSTANCE_TYPE_MATRIX_MOTION_NV = 1,
    VK_ACCELERATION_STRUCTURE_MOTION_INSTANCE_TYPE_SRT_MOTION_NV = 2,
} VkAccelerationStructureMotionInstanceTypeNV;
```

## Description

- [VK\_ACCELERATION\_STRUCTURE\_MOTION\_INSTANCE\_TYPE\_STATIC\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInstanceTypeNV.html) specifies that the instance is a static instance with no instance motion.
- [VK\_ACCELERATION\_STRUCTURE\_MOTION\_INSTANCE\_TYPE\_MATRIX\_MOTION\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInstanceTypeNV.html) specifies that the instance is a motion instance with motion specified by interpolation between two matrices.
- [VK\_ACCELERATION\_STRUCTURE\_MOTION\_INSTANCE\_TYPE\_SRT\_MOTION\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInstanceTypeNV.html) specifies that the instance is a motion instance with motion specified by interpolation in the SRT decomposition.

## See Also

[VK\_NV\_ray\_tracing\_motion\_blur](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing_motion_blur.html), [VkAccelerationStructureMotionInstanceNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInstanceNV.html)
