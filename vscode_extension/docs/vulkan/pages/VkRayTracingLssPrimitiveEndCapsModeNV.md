[**VkRayTracingLssPrimitiveEndCapsModeNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingLssPrimitiveEndCapsModeNV.html) — LSS endcaps mode

The default behavior with endcaps in an LSS chain is that both endcaps will be enabled for all beginning and end points. To change the LSS chain’s endcaps mode use [VkAccelerationStructureGeometryLinearSweptSpheresDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryLinearSweptSpheresDataNV.html)::`endCapsMode`. The possible values for `endCapsMode` are:

```c
// Provided by VK_NV_ray_tracing_linear_swept_spheres
typedef enum VkRayTracingLssPrimitiveEndCapsModeNV {
    VK_RAY_TRACING_LSS_PRIMITIVE_END_CAPS_MODE_NONE_NV = 0,
    VK_RAY_TRACING_LSS_PRIMITIVE_END_CAPS_MODE_CHAINED_NV = 1,
} VkRayTracingLssPrimitiveEndCapsModeNV;
```

## Description

- [VK\_RAY\_TRACING\_LSS\_PRIMITIVE\_END\_CAPS\_MODE\_NONE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingLssPrimitiveEndCapsModeNV.html) disables all endcaps and the chain boundaries have no influence.
- [VK\_RAY\_TRACING\_LSS\_PRIMITIVE\_END\_CAPS\_MODE\_CHAINED\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingLssPrimitiveEndCapsModeNV.html) specifies that when [VK\_RAY\_TRACING\_LSS\_INDEXING\_MODE\_SUCCESSIVE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingLssIndexingModeNV.html) is used as indexing mode for the LSS primitive, the first primitive in each chain will have both endcaps enabled, and every following primitive in the chain only has endcaps at the trailing position enabled.

## See Also

[VK\_NV\_ray\_tracing\_linear\_swept\_spheres](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing_linear_swept_spheres.html), [VkAccelerationStructureGeometryLinearSweptSpheresDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryLinearSweptSpheresDataNV.html)
