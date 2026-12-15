[**VkAccelerationStructureMotionInstanceNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInstanceNV.html) — Structure specifying a single acceleration structure motion instance for building into an acceleration structure geometry

*Acceleration structure motion instances* **can** be built into top-level acceleration structures. Each acceleration structure instance is a separate entry in the top-level acceleration structure which includes all the geometry of a bottom-level acceleration structure at a transformed location including a type of motion and parameters to determine the motion of the instance over time.

An acceleration structure motion instance is defined by the structure:

```c
// Provided by VK_NV_ray_tracing_motion_blur
typedef struct VkAccelerationStructureMotionInstanceNV {
    VkAccelerationStructureMotionInstanceTypeNV type;
    VkAccelerationStructureMotionInstanceFlagsNV flags;
    VkAccelerationStructureMotionInstanceDataNV data;
} VkAccelerationStructureMotionInstanceNV;
```

## Members

- `type` is a [VkAccelerationStructureMotionInstanceTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInstanceTypeNV.html) enumerant identifying which type of motion instance this is and which type of the union is valid.
- `flags` is currently unused, but is required to keep natural alignment of `data`.
- `data` is a [VkAccelerationStructureMotionInstanceDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInstanceDataNV.html) containing motion instance data for this instance.

## Description

> If writing this other than with a standard C compiler, note that the final structure should be 152 bytes in size.

## See Also

[VK\_NV\_ray\_tracing\_motion\_blur](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing_motion_blur.html), [VkAccelerationStructureMotionInstanceDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInstanceDataNV.html), [VkAccelerationStructureMotionInstanceFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInstanceFlagsNV.html), [VkAccelerationStructureMotionInstanceTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInstanceTypeNV.html)
