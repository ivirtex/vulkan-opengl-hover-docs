[**VkAccelerationStructureTrianglesOpacityMicromapEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTrianglesOpacityMicromapEXT.html) — Structure specifying an opacity micromap in a bottom-level acceleration structure

The `VkAccelerationStructureTrianglesOpacityMicromapEXT` structure is defined as:

```c
// Provided by VK_EXT_opacity_micromap
typedef struct VkAccelerationStructureTrianglesOpacityMicromapEXT {
    VkStructureType sType;
    void* pNext;
    VkIndexType indexType;
    VkDeviceOrHostAddressConstKHR indexBuffer;
    VkDeviceSize indexStride;
    uint32_t baseTriangle;
    uint32_t usageCountsCount;
    const VkMicromapUsageEXT* pUsageCounts;
    const VkMicromapUsageEXT* const* ppUsageCounts;
    VkMicromapEXT micromap;
} VkAccelerationStructureTrianglesOpacityMicromapEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `indexType` is the type of triangle indices used when indexing this micromap.
- `indexBuffer` is a device or host address of memory containing the triangle indices. When `indexType` is [VK\_INDEX\_TYPE\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html) it **must** be `NULL`.
- `indexStride` is the byte stride between triangle indices.
- `baseTriangle` is the base value added to the non-negative triangle indices.
- `usageCountsCount` specifies the number of usage counts structures that will be used to determine the size of this micromap.
- `pUsageCounts` is a pointer to an array of [VkMicromapUsageEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapUsageEXT.html) structures.
- `ppUsageCounts` is a pointer to an array of pointers to [VkMicromapUsageEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapUsageEXT.html) structures.
- `micromap` is the handle to the micromap object to include in this geometry.

## Description

If `VkAccelerationStructureTrianglesOpacityMicromapEXT` is included in the `pNext` chain of a [VkAccelerationStructureDenseGeometryFormatTrianglesDataAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureDenseGeometryFormatTrianglesDataAMDX.html) or [VkAccelerationStructureGeometryTrianglesDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryTrianglesDataKHR.html) structure, that geometry will reference that micromap.

For each triangle in the geometry, the acceleration structure build fetches an index from `indexBuffer` using `indexType` and `indexStride` if present. If `indexType` is [VK\_INDEX\_TYPE\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), then the index used is the index of the triangle in the geometry.

If that value is the unsigned cast of one of the values from [VkOpacityMicromapSpecialIndexEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapSpecialIndexEXT.html) then that triangle behaves as described for that special value in [Ray Opacity Micromap](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#ray-opacity-micromap).

Otherwise that triangle uses the opacity micromap information from micromap at that index plus `baseTriangle`.

Only one of `pUsageCounts` or `ppUsageCounts` **can** be a valid pointer, the other **must** be `NULL`. The elements of the non-`NULL` array describe the total count used to build this geometry. For a given `format` and `subdivisionLevel` the number of triangles in this geometry matching those values after indirection and special index handling **must** be equal to the sum of matching `count` provided.

If `micromap` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), then every value read from `indexBuffer` **must** be one of the values in [VkOpacityMicromapSpecialIndexEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapSpecialIndexEXT.html).

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTrianglesOpacityMicromapEXT.html#_description)

## See Also

[VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html), [VkDeviceOrHostAddressConstKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceOrHostAddressConstKHR.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), [VkMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapEXT.html), [VkMicromapUsageEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapUsageEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
