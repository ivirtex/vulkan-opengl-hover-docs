[**VkAccelerationStructureGeometryTrianglesDataKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryTrianglesDataKHR.html) — Structure specifying a triangle geometry in a bottom-level acceleration structure

The `VkAccelerationStructureGeometryTrianglesDataKHR` structure is defined as:

```c
// Provided by VK_KHR_acceleration_structure
typedef struct VkAccelerationStructureGeometryTrianglesDataKHR {
    VkStructureType sType;
    const void* pNext;
    VkFormat vertexFormat;
    VkDeviceOrHostAddressConstKHR vertexData;
    VkDeviceSize vertexStride;
    uint32_t maxVertex;
    VkIndexType indexType;
    VkDeviceOrHostAddressConstKHR indexData;
    VkDeviceOrHostAddressConstKHR transformData;
} VkAccelerationStructureGeometryTrianglesDataKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `vertexFormat` is the [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) of each vertex element.
- `vertexData` is a device or host address of memory containing vertex data for this geometry.
- `vertexStride` is the stride in bytes between each vertex.
- `maxVertex` is the number of vertices in `vertexData` minus one.
- `indexType` is the [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html) of each index element.
- `indexData` is a device or host address of memory containing index data for this geometry. When `indexType` is [VK\_INDEX\_TYPE\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html) it **must** be `NULL`.
- `transformData` is a device or host address to memory containing an optional reference to a [VkTransformMatrixKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTransformMatrixKHR.html) structure describing a transformation from the space in which the vertices in this geometry are described to the space in which the acceleration structure is defined.

## Description

> Unlike the stride for vertex buffers in [VkVertexInputBindingDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputBindingDescription.html) for graphics pipelines which must not exceed `maxVertexInputBindingStride`, `vertexStride` for acceleration structure geometry is instead restricted to being a 32-bit value.

### Valid Usage

- `vertexStride` **must** be a multiple of the size in bytes of the smallest component of `vertexFormat`
- `vertexStride` **must** be less than or equal to 232-1
- The [format features](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-buffer-view-format-features) of `vertexFormat` **must** contain [VK\_FORMAT\_FEATURE\_ACCELERATION\_STRUCTURE\_VERTEX\_BUFFER\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
- `indexType` **must** be [VK\_INDEX\_TYPE\_UINT16](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), [VK\_INDEX\_TYPE\_UINT32](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), or [VK\_INDEX\_TYPE\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html)

## See Also

[VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [VkAccelerationStructureGeometryDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryDataKHR.html), [VkDeviceOrHostAddressConstKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceOrHostAddressConstKHR.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
