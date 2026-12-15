[**VkAccelerationStructureTrianglesOpacityMicromapKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTrianglesOpacityMicromapKHR.html) — Structure specifying an opacity micromap in a bottom-level acceleration structure

The `VkAccelerationStructureTrianglesOpacityMicromapKHR` structure is defined as:

```c
// Provided by VK_KHR_opacity_micromap
typedef struct VkAccelerationStructureTrianglesOpacityMicromapKHR {
    VkStructureType sType;
    void* pNext;
    VkIndexType indexType;
    VkDeviceAddress indexBuffer;
    VkDeviceSize indexStride;
    uint32_t baseTriangle;
    VkAccelerationStructureKHR micromap;
} VkAccelerationStructureTrianglesOpacityMicromapKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `indexType` is the type of triangle indices used when indexing this micromap.
- `indexBuffer` is the address containing the triangle indices.
- `indexStride` is the byte stride between triangle indices.
- `baseTriangle` is the base value added to the non-negative triangle indices.
- `micromap` is the handle to the micromap object to include in this geometry.

## Description

If `VkAccelerationStructureTrianglesOpacityMicromapKHR` is included in the `pNext` chain of a [VkAccelerationStructureDenseGeometryFormatTrianglesDataAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureDenseGeometryFormatTrianglesDataAMDX.html) or [VkAccelerationStructureGeometryTrianglesDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryTrianglesDataKHR.html) structure, that geometry will reference that micromap.

For each triangle in the geometry, the acceleration structure build fetches an index from `indexBuffer` using `indexType` and `indexStride` if present. If `indexType` is [VK\_INDEX\_TYPE\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), then the index used is the index of the triangle in the geometry.

If that value is the unsigned cast of one of the values from [VkOpacityMicromapSpecialIndexKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapSpecialIndexKHR.html) then that triangle behaves as described for that special value in [Ray Opacity Micromap](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#ray-opacity-micromap).

Otherwise that triangle uses the opacity micromap information from `micromap` at that index plus `baseTriangle`.

### Valid Usage

- `indexType` **must** be [VK\_INDEX\_TYPE\_UINT8](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), [VK\_INDEX\_TYPE\_UINT16](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), [VK\_INDEX\_TYPE\_UINT32](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), or [VK\_INDEX\_TYPE\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html)
- If `indexType` is [VK\_INDEX\_TYPE\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), `indexBuffer` **must** be 0
- If `indexType` is not [VK\_INDEX\_TYPE\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), `indexBuffer` **must** be a valid [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html)
- If `indexType` is not [VK\_INDEX\_TYPE\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), `indexStride` **must** be a multiple of the size in bytes of `indexType`
- If `indexType` is not [VK\_INDEX\_TYPE\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), `indexStride` **must** be less than or equal to 232-1
- If `indexType` is [VK\_INDEX\_TYPE\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), for each triangle index in the geometry, index plus `baseTriangle` **must** be less than *numTriangles*, where *numTriangles* is given by the sum of all `count` parameters in the `pUsageCounts` or `ppUsageCounts` provided to the micromap’s build command
- If `indexType` is [VK\_INDEX\_TYPE\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), `micromap` **must** not be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html)

## See Also

[VK\_KHR\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_opacity_micromap.html), [VkAccelerationStructureKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureKHR.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
