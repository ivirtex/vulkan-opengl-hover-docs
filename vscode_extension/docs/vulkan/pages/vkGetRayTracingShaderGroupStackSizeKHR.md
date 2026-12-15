[**vkGetRayTracingShaderGroupStackSizeKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetRayTracingShaderGroupStackSizeKHR.html) — Query ray tracing pipeline shader group shader stack size

To query the pipeline stack size of shaders in a shader group in the ray tracing pipeline, call:

```c
// Provided by VK_KHR_ray_tracing_pipeline
VkDeviceSize vkGetRayTracingShaderGroupStackSizeKHR(
    VkDevice device,
    VkPipeline pipeline,
    uint32_t group,
    VkShaderGroupShaderKHR groupShader);
```

## Parameters

- `device` is the logical device containing the ray tracing pipeline.
- `pipeline` is the ray tracing pipeline object containing the shader groups.
- `group` is the index of the shader group to query.
- `groupShader` is the type of shader from the group to query.

## Description

The return value is the ray tracing pipeline stack size in bytes for the specified shader as called from the specified shader group.

### Valid Usage

- `pipeline` **must** be a ray tracing pipeline
- The value of `group` **must** be less than the number of shader groups in `pipeline`
- The shader identified by `groupShader` in `group` **must** not be [VK\_SHADER\_UNUSED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SHADER_UNUSED_KHR.html)

## See Also

[VK\_KHR\_ray\_tracing\_pipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_ray_tracing_pipeline.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html), [VkShaderGroupShaderKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderGroupShaderKHR.html)
