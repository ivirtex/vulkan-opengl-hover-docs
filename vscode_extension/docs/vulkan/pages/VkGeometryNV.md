[**VkGeometryNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryNV.html) — Structure specifying a geometry in a bottom-level acceleration structure

The `VkGeometryNV` structure describes geometry in a bottom-level acceleration structure and is defined as:

```c
// Provided by VK_NV_ray_tracing
typedef struct VkGeometryNV {
    VkStructureType sType;
    const void* pNext;
    VkGeometryTypeKHR geometryType;
    VkGeometryDataNV geometry;
    VkGeometryFlagsKHR flags;
} VkGeometryNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `geometryType` specifies the [VkGeometryTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeKHR.html) which this geometry refers to.
- `geometry` contains the geometry data as described in [VkGeometryDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryDataNV.html).
- `flags` has [VkGeometryFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryFlagBitsKHR.html) describing options for this geometry.

### Valid Usage

- `geometryType` **must** be [VK\_GEOMETRY\_TYPE\_TRIANGLES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeNV.html) or [VK\_GEOMETRY\_TYPE\_AABBS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeNV.html)

## See Also

[VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html), [VkAccelerationStructureInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureInfoNV.html), [VkGeometryDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryDataNV.html), [VkGeometryFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryFlagsKHR.html), [VkGeometryTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
