[**VkGeometryTypeKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeKHR.html) — Enum specifying which type of geometry is provided

Geometry types are specified by [VkGeometryTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeKHR.html), which takes values:

```c
// Provided by VK_KHR_acceleration_structure
typedef enum VkGeometryTypeKHR {
    VK_GEOMETRY_TYPE_TRIANGLES_KHR = 0,
    VK_GEOMETRY_TYPE_AABBS_KHR = 1,
    VK_GEOMETRY_TYPE_INSTANCES_KHR = 2,
  // Provided by VK_NV_ray_tracing_linear_swept_spheres
    VK_GEOMETRY_TYPE_SPHERES_NV = 1000429004,
  // Provided by VK_NV_ray_tracing_linear_swept_spheres
    VK_GEOMETRY_TYPE_LINEAR_SWEPT_SPHERES_NV = 1000429005,
#ifdef VK_ENABLE_BETA_EXTENSIONS
  // Provided by VK_AMDX_dense_geometry_format
    VK_GEOMETRY_TYPE_DENSE_GEOMETRY_FORMAT_TRIANGLES_AMDX = 1000478000,
#endif
  // Provided by VK_KHR_opacity_micromap
    VK_GEOMETRY_TYPE_MICROMAP_KHR = 1000623000,
  // Provided by VK_NV_ray_tracing
    VK_GEOMETRY_TYPE_TRIANGLES_NV = VK_GEOMETRY_TYPE_TRIANGLES_KHR,
  // Provided by VK_NV_ray_tracing
    VK_GEOMETRY_TYPE_AABBS_NV = VK_GEOMETRY_TYPE_AABBS_KHR,
} VkGeometryTypeKHR;
```

```c
// Provided by VK_NV_ray_tracing
// Equivalent to VkGeometryTypeKHR
typedef VkGeometryTypeKHR VkGeometryTypeNV;
```

## Description

- [VK\_GEOMETRY\_TYPE\_TRIANGLES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeNV.html) specifies a geometry type consisting of [triangles](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#ray-tracing-triangle-primitive).
- [VK\_GEOMETRY\_TYPE\_AABBS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeNV.html) specifies a geometry type consisting of [axis-aligned bounding boxes](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#aabb-primitive).
- [VK\_GEOMETRY\_TYPE\_INSTANCES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeNV.html) specifies a geometry type consisting of acceleration structure instances.
- [VK\_GEOMETRY\_TYPE\_DENSE\_GEOMETRY\_FORMAT\_TRIANGLES\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeNV.html) specifies a geometry type consisting of triangles from compressed data.
- [VK\_GEOMETRY\_TYPE\_SPHERES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeNV.html) specifies a geometry type consisting of [spheres](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#sphere-primitive).
- [VK\_GEOMETRY\_TYPE\_LINEAR\_SWEPT\_SPHERES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeNV.html) specifies a geometry type consisting of [linear swept spheres](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#linear-swept-sphere-primitive).
- VK\_GEOMETRY\_TYPE\_MICROMAP\_KHR specifies a geometry type consisting of a [micromap array](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#micromap).

## See Also

[VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html), [VkAccelerationStructureGeometryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryKHR.html), [VkGeometryNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryNV.html)
