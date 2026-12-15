[**VkTransformMatrixKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkTransformMatrixKHR.html) — Structure specifying a 3x4 affine transformation matrix

The `VkTransformMatrixKHR` structure is defined as:

```c
// Provided by VK_KHR_acceleration_structure
typedef struct VkTransformMatrixKHR {
    float matrix[3][4];
} VkTransformMatrixKHR;
```

```c
// Provided by VK_NV_ray_tracing
// Equivalent to VkTransformMatrixKHR
typedef VkTransformMatrixKHR VkTransformMatrixNV;
```

## Members

- `matrix` is a 3x4 row-major affine transformation matrix.

### Valid Usage

- The first three columns of `matrix` **must** define an invertible 3x3 matrix

## See Also

[VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html), [VkAccelerationStructureInstanceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureInstanceKHR.html), [VkAccelerationStructureMatrixMotionInstanceNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMatrixMotionInstanceNV.html), [VkPartitionedAccelerationStructureWriteInstanceDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureWriteInstanceDataNV.html)
