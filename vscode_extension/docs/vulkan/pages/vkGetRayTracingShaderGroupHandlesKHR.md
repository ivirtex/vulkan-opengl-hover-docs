[**vkGetRayTracingShaderGroupHandlesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetRayTracingShaderGroupHandlesKHR.html) — Query ray tracing pipeline shader group handles

To query the opaque handles of shaders in the ray tracing pipeline, call:

```c
// Provided by VK_KHR_ray_tracing_pipeline
VkResult vkGetRayTracingShaderGroupHandlesKHR(
    VkDevice device,
    VkPipeline pipeline,
    uint32_t firstGroup,
    uint32_t groupCount,
    size_t dataSize,
    void* pData);
```

```c
// Provided by VK_NV_ray_tracing
// Equivalent to vkGetRayTracingShaderGroupHandlesKHR
VkResult vkGetRayTracingShaderGroupHandlesNV(
    VkDevice device,
    VkPipeline pipeline,
    uint32_t firstGroup,
    uint32_t groupCount,
    size_t dataSize,
    void* pData);
```

## Parameters

- `device` is the logical device containing the ray tracing pipeline.
- `pipeline` is the ray tracing pipeline object containing the shaders.
- `firstGroup` is the index of the first group to retrieve a handle for from the [VkRayTracingPipelineCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoKHR.html)::`pGroups` or [VkRayTracingPipelineCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoNV.html)::`pGroups` array.
- `groupCount` is the number of shader handles to retrieve.
- `dataSize` is the size in bytes of the buffer pointed to by `pData`.
- `pData` is a pointer to an application-allocated buffer where the results will be written.

## Description

On success, an array of `groupCount` shader handles will be written to `pData`, with each element being of size [VkPhysicalDeviceRayTracingPipelinePropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceRayTracingPipelinePropertiesKHR.html)::`shaderGroupHandleSize`. The first handle written corresponds to the group identified by `firstGroup`, with subsequent handles corresponding to consecutive shader groups in the order they appear in the [VkRayTracingPipelineCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoKHR.html)::`pGroups` or [VkRayTracingPipelineCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoNV.html)::`pGroups` array.

If `pipeline` was created with [VK\_PIPELINE\_CREATE\_LIBRARY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html) and the [pipelineLibraryGroupHandles](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-pipelineLibraryGroupHandles) feature is enabled applications **can** query group handles from that pipeline, even if the pipeline is a library and is never bound to a command buffer. These group handles remain bitwise identical for any `pipeline` which references the pipeline library. Group indices are assigned as-if the pipeline was created without [VK\_PIPELINE\_CREATE\_LIBRARY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html).

### Valid Usage

- `pipeline` **must** be a ray tracing pipeline
- `firstGroup` **must** be less than the number of shader groups in `pipeline`
- The sum of `firstGroup` and `groupCount` **must** be less than or equal to the number of shader groups in `pipeline`
- `dataSize` **must** be at least [VkPhysicalDeviceRayTracingPipelinePropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceRayTracingPipelinePropertiesKHR.html)::`shaderGroupHandleSize` × `groupCount`
- If the [pipelineLibraryGroupHandles](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-pipelineLibraryGroupHandles) feature is not enabled, `pipeline` **must** not have been created with [VK\_PIPELINE\_CREATE\_LIBRARY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_ray\_tracing\_pipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_ray_tracing_pipeline.html), [VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html)
