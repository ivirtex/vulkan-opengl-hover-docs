[**vkCompileDeferredNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCompileDeferredNV.html) — Deferred compilation of shaders

To compile a deferred shader in a pipeline call:

```c
// Provided by VK_NV_ray_tracing
VkResult vkCompileDeferredNV(
    VkDevice device,
    VkPipeline pipeline,
    uint32_t shader);
```

## Parameters

- `device` is the logical device containing the ray tracing pipeline.
- `pipeline` is the ray tracing pipeline object containing the shaders.
- `shader` is the index of the shader to compile.

### Valid Usage

- `pipeline` **must** be a ray tracing pipeline
- `pipeline` **must** have been created with [VK\_PIPELINE\_CREATE\_DEFER\_COMPILE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
- `shader` **must** not have been called as a deferred compile before

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html)
