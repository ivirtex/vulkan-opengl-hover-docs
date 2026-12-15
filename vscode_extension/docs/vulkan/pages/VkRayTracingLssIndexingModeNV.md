[**VkRayTracingLssIndexingModeNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingLssIndexingModeNV.html) — LSS indexing mode

Chaining LSS primitives **can** be achieved by specifying an index buffer in [VkAccelerationStructureGeometryLinearSweptSpheresDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryLinearSweptSpheresDataNV.html)::`indexData` and setting [VkAccelerationStructureGeometryLinearSweptSpheresDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryLinearSweptSpheresDataNV.html)::`indexingMode` to one of [VkRayTracingLssIndexingModeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingLssIndexingModeNV.html) values:

```c
// Provided by VK_NV_ray_tracing_linear_swept_spheres
typedef enum VkRayTracingLssIndexingModeNV {
    VK_RAY_TRACING_LSS_INDEXING_MODE_LIST_NV = 0,
    VK_RAY_TRACING_LSS_INDEXING_MODE_SUCCESSIVE_NV = 1,
} VkRayTracingLssIndexingModeNV;
```

## Description

- [VK\_RAY\_TRACING\_LSS\_INDEXING\_MODE\_LIST\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingLssIndexingModeNV.html) specifies that a list of indices is provided where each consecutive pair of indices defines an LSS primitive.
- [VK\_RAY\_TRACING\_LSS\_INDEXING\_MODE\_SUCCESSIVE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingLssIndexingModeNV.html) specifies a successive implicit indexing format, in which each LSS primitive is defined by two successive positions and radii, (k, k + 1), where k is a single index provided in the index buffer. In this indexing scheme, there is a 1:1 mapping between the index buffer and primitive index within the geometry.

## See Also

[VK\_NV\_ray\_tracing\_linear\_swept\_spheres](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing_linear_swept_spheres.html), [VkAccelerationStructureGeometryLinearSweptSpheresDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryLinearSweptSpheresDataNV.html)
