[**VkCompressedTriangleFormatAMDX**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompressedTriangleFormatAMDX.html) — Available compressed triangle formats

The [VkCompressedTriangleFormatAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompressedTriangleFormatAMDX.html) enumeration is defined as:

```c
// Provided by VK_AMDX_dense_geometry_format
typedef enum VkCompressedTriangleFormatAMDX {
    VK_COMPRESSED_TRIANGLE_FORMAT_DGF1_AMDX = 0,
} VkCompressedTriangleFormatAMDX;
```

## Description

- [VK\_COMPRESSED\_TRIANGLE\_FORMAT\_DGF1\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompressedTriangleFormatAMDX.html) specifies that the compressed triangle data is in [Dense Geometry Format](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#dense-geometry-format), version 1, consisting of an array of 128B DGF blocks.

## See Also

[VK\_AMDX\_dense\_geometry\_format](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMDX_dense_geometry_format.html), [VkAccelerationStructureDenseGeometryFormatTrianglesDataAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureDenseGeometryFormatTrianglesDataAMDX.html)
