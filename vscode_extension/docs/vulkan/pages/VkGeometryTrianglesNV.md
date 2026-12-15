[**VkGeometryTrianglesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTrianglesNV.html) — Structure specifying a triangle geometry in a bottom-level acceleration structure

The `VkGeometryTrianglesNV` structure specifies triangle geometry in a bottom-level acceleration structure and is defined as:

```c
// Provided by VK_NV_ray_tracing
typedef struct VkGeometryTrianglesNV {
    VkStructureType sType;
    const void* pNext;
    VkBuffer vertexData;
    VkDeviceSize vertexOffset;
    uint32_t vertexCount;
    VkDeviceSize vertexStride;
    VkFormat vertexFormat;
    VkBuffer indexData;
    VkDeviceSize indexOffset;
    uint32_t indexCount;
    VkIndexType indexType;
    VkBuffer transformData;
    VkDeviceSize transformOffset;
} VkGeometryTrianglesNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `vertexData` is the buffer containing vertex data for this geometry.
- `vertexOffset` is the offset in bytes within `vertexData` containing vertex data for this geometry.
- `vertexCount` is the number of valid vertices.
- `vertexStride` is the stride in bytes between each vertex.
- `vertexFormat` is a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) describing the format of each vertex element.
- `indexData` is the buffer containing index data for this geometry.
- `indexOffset` is the offset in bytes within `indexData` containing index data for this geometry.
- `indexCount` is the number of indices to include in this geometry.
- `indexType` is a [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html) describing the format of each index.
- `transformData` is an optional buffer containing a [VkTransformMatrixNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkTransformMatrixNV.html) structure defining a transformation to be applied to this geometry.
- `transformOffset` is the offset in bytes in `transformData` of the transform information described above.

## Description

If `indexType` is [VK\_INDEX\_TYPE\_NONE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), then this structure describes a set of triangles determined by `vertexCount`. Otherwise, this structure describes a set of indexed triangles determined by `indexCount`.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTrianglesNV.html#_description)

## See Also

[VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html), [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkGeometryDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryDataNV.html), [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
