[**VkAccelerationStructureDenseGeometryFormatTrianglesDataAMDX**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureDenseGeometryFormatTrianglesDataAMDX.html) — Structure specifying acceleration structure DGF compressed triangle data

If a `VkAccelerationStructureDenseGeometryFormatTrianglesDataAMDX` structure is included in the `pNext` chain of a [VkAccelerationStructureGeometryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryKHR.html) structure whose `geometryType` member is [VK\_GEOMETRY\_TYPE\_DENSE\_GEOMETRY\_FORMAT\_TRIANGLES\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeNV.html), then that structure defines triangle geometry using compressed data.

The `VkAccelerationStructureDenseGeometryFormatTrianglesDataAMDX` structure is defined as:

```c
// Provided by VK_AMDX_dense_geometry_format
typedef struct VkAccelerationStructureDenseGeometryFormatTrianglesDataAMDX {
    VkStructureType sType;
    const void* pNext;
    VkDeviceOrHostAddressConstKHR compressedData;
    VkDeviceSize dataSize;
    uint32_t numTriangles;
    uint32_t numVertices;
    uint32_t maxPrimitiveIndex;
    uint32_t maxGeometryIndex;
    VkCompressedTriangleFormatAMDX format;
} VkAccelerationStructureDenseGeometryFormatTrianglesDataAMDX;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `compressedData` specifies the base address of the compressed data.
- `dataSize` specifies the size of the compressed data.
- `numTriangles` specifies the total number of triangles encoded in the compressed data.
- `numVertices` specifies the number of vertices in the compressed data.
- `maxPrimitiveIndex` specifies the maximum primitive index encoded in the compressed data.
- `maxGeometryIndex` specifies the maximum geometry index encoded in the compressed data.
- `format` specifies the [VkCompressedTriangleFormatAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompressedTriangleFormatAMDX.html) format of the compressed data.

## Description

If `format` is [VK\_COMPRESSED\_TRIANGLE\_FORMAT\_DGF1\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompressedTriangleFormatAMDX.html), `numVertices` specifies the sum of vertex counts across all blocks.

### Valid Usage

- The buffer from which `compressedData.deviceAddress` is queried **must** have been created with the [VK\_BUFFER\_USAGE\_2\_COMPRESSED\_DATA\_DGF1\_BIT\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) usage flag set
- The [`VkPhysicalDeviceDenseGeometryFormatFeaturesAMDX`::`denseGeometryFormat`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-denseGeometryFormat) feature **must** be enabled
- If `format` is VK\_COMPRESSED\_TRIANGLE\_FORMAT\_DGF1\_AMDX, then `compressedData` **must** be aligned to [VK\_COMPRESSED\_TRIANGLE\_FORMAT\_DGF1\_BYTE\_ALIGNMENT\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VK_COMPRESSED_TRIANGLE_FORMAT_DGF1_BYTE_ALIGNMENT_AMDX.html) (128) bytes
- If `format` is VK\_COMPRESSED\_TRIANGLE\_FORMAT\_DGF1\_AMDX, then `dataSize` **must** be a multiple of [VK\_COMPRESSED\_TRIANGLE\_FORMAT\_DGF1\_BYTE\_STRIDE\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VK_COMPRESSED_TRIANGLE_FORMAT_DGF1_BYTE_STRIDE_AMDX.html) (128) bytes

## See Also

[VK\_AMDX\_dense\_geometry\_format](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMDX_dense_geometry_format.html), [VkCompressedTriangleFormatAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompressedTriangleFormatAMDX.html), [VkDeviceOrHostAddressConstKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceOrHostAddressConstKHR.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
