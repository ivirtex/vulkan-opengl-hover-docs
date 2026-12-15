[**VkShaderGroupShaderKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderGroupShaderKHR.html) — Shader group shaders

Possible values of `groupShader` in [vkGetRayTracingShaderGroupStackSizeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetRayTracingShaderGroupStackSizeKHR.html) are:

```c
// Provided by VK_KHR_ray_tracing_pipeline
typedef enum VkShaderGroupShaderKHR {
    VK_SHADER_GROUP_SHADER_GENERAL_KHR = 0,
    VK_SHADER_GROUP_SHADER_CLOSEST_HIT_KHR = 1,
    VK_SHADER_GROUP_SHADER_ANY_HIT_KHR = 2,
    VK_SHADER_GROUP_SHADER_INTERSECTION_KHR = 3,
} VkShaderGroupShaderKHR;
```

## Description

- [VK\_SHADER\_GROUP\_SHADER\_GENERAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderGroupShaderKHR.html) uses the shader specified in the group with [VkRayTracingShaderGroupCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupCreateInfoKHR.html)::`generalShader`
- [VK\_SHADER\_GROUP\_SHADER\_CLOSEST\_HIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderGroupShaderKHR.html) uses the shader specified in the group with [VkRayTracingShaderGroupCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupCreateInfoKHR.html)::`closestHitShader`
- [VK\_SHADER\_GROUP\_SHADER\_ANY\_HIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderGroupShaderKHR.html) uses the shader specified in the group with [VkRayTracingShaderGroupCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupCreateInfoKHR.html)::`anyHitShader`
- [VK\_SHADER\_GROUP\_SHADER\_INTERSECTION\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderGroupShaderKHR.html) uses the shader specified in the group with [VkRayTracingShaderGroupCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupCreateInfoKHR.html)::`intersectionShader`

## See Also

[VK\_KHR\_ray\_tracing\_pipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_ray_tracing_pipeline.html), [vkGetRayTracingShaderGroupStackSizeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetRayTracingShaderGroupStackSizeKHR.html)
