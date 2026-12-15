[**VkGeometryDataNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryDataNV.html) — Structure specifying geometry in a bottom-level acceleration structure

The `VkGeometryDataNV` structure specifies geometry in a bottom-level acceleration structure and is defined as:

```c
// Provided by VK_NV_ray_tracing
typedef struct VkGeometryDataNV {
    VkGeometryTrianglesNV triangles;
    VkGeometryAABBNV aabbs;
} VkGeometryDataNV;
```

## Members

- `triangles` contains triangle data if [VkGeometryNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryNV.html)::`geometryType` is [VK\_GEOMETRY\_TYPE\_TRIANGLES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeNV.html).
- `aabbs` contains axis-aligned bounding box data if [VkGeometryNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryNV.html)::`geometryType` is [VK\_GEOMETRY\_TYPE\_AABBS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeNV.html).

## See Also

[VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html), [VkGeometryAABBNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryAABBNV.html), [VkGeometryNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryNV.html), [VkGeometryTrianglesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTrianglesNV.html)
