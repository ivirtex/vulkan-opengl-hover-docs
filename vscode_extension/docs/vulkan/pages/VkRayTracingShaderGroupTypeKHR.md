[**VkRayTracingShaderGroupTypeKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupTypeKHR.html) — Shader group types

The [VkRayTracingShaderGroupTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupTypeKHR.html) enumeration is defined as:

```c
// Provided by VK_KHR_ray_tracing_pipeline
typedef enum VkRayTracingShaderGroupTypeKHR {
    VK_RAY_TRACING_SHADER_GROUP_TYPE_GENERAL_KHR = 0,
    VK_RAY_TRACING_SHADER_GROUP_TYPE_TRIANGLES_HIT_GROUP_KHR = 1,
    VK_RAY_TRACING_SHADER_GROUP_TYPE_PROCEDURAL_HIT_GROUP_KHR = 2,
  // Provided by VK_NV_ray_tracing
    VK_RAY_TRACING_SHADER_GROUP_TYPE_GENERAL_NV = VK_RAY_TRACING_SHADER_GROUP_TYPE_GENERAL_KHR,
  // Provided by VK_NV_ray_tracing
    VK_RAY_TRACING_SHADER_GROUP_TYPE_TRIANGLES_HIT_GROUP_NV = VK_RAY_TRACING_SHADER_GROUP_TYPE_TRIANGLES_HIT_GROUP_KHR,
  // Provided by VK_NV_ray_tracing
    VK_RAY_TRACING_SHADER_GROUP_TYPE_PROCEDURAL_HIT_GROUP_NV = VK_RAY_TRACING_SHADER_GROUP_TYPE_PROCEDURAL_HIT_GROUP_KHR,
} VkRayTracingShaderGroupTypeKHR;
```

```c
// Provided by VK_NV_ray_tracing
// Equivalent to VkRayTracingShaderGroupTypeKHR
typedef VkRayTracingShaderGroupTypeKHR VkRayTracingShaderGroupTypeNV;
```

## Description

- [VK\_RAY\_TRACING\_SHADER\_GROUP\_TYPE\_GENERAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupTypeNV.html) specifies a shader group with a single [VK\_SHADER\_STAGE\_RAYGEN\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html), [VK\_SHADER\_STAGE\_MISS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html), or [VK\_SHADER\_STAGE\_CALLABLE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) shader in it.
- [VK\_RAY\_TRACING\_SHADER\_GROUP\_TYPE\_TRIANGLES\_HIT\_GROUP\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupTypeNV.html) specifies a shader group that only hits triangles and **must** not contain an intersection shader, only closest hit and any-hit shaders.
- [VK\_RAY\_TRACING\_SHADER\_GROUP\_TYPE\_PROCEDURAL\_HIT\_GROUP\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupTypeNV.html) specifies a shader group that only intersects with custom geometry and **must** contain an intersection shader and **may** contain closest hit and any-hit shaders.

> For current group types, the hit group type could be inferred from the presence or absence of the intersection shader, but we provide the type explicitly for future hit groups that do not have that property.

## See Also

[VK\_KHR\_ray\_tracing\_pipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_ray_tracing_pipeline.html), [VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html), [VkRayTracingShaderGroupCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupCreateInfoKHR.html), [VkRayTracingShaderGroupCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupCreateInfoNV.html)
