[**vkCreateExecutionGraphPipelinesAMDX**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateExecutionGraphPipelinesAMDX.html) — Creates a new execution graph pipeline object

To create execution graph pipelines, call:

```c
// Provided by VK_AMDX_shader_enqueue
VkResult vkCreateExecutionGraphPipelinesAMDX(
    VkDevice device,
    VkPipelineCache pipelineCache,
    uint32_t createInfoCount,
    const VkExecutionGraphPipelineCreateInfoAMDX* pCreateInfos,
    const VkAllocationCallbacks* pAllocator,
    VkPipeline* pPipelines);
```

## Parameters

- `device` is the logical device that creates the execution graph pipelines.
- `pipelineCache` is either [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), indicating that pipeline caching is disabled; or the handle of a valid [pipeline cache](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-cache) object, in which case use of that cache is enabled for the duration of the command. The implementation **must** not access this object outside of the duration of this command.
- `createInfoCount` is the length of the `pCreateInfos` and `pPipelines` arrays.
- `pCreateInfos` is a pointer to an array of [VkExecutionGraphPipelineCreateInfoAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkExecutionGraphPipelineCreateInfoAMDX.html) structures.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pPipelines` is a pointer to an array of [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html) handles in which the resulting execution graph pipeline objects are returned.

## Description

Pipelines are created and returned as described for [Multiple Pipeline Creation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-multiple).

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateExecutionGraphPipelinesAMDX.html#_description)

### Return Codes

On success, this command returns

`VK_PIPELINE_COMPILE_REQUIRED_EXT`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_AMDX\_shader\_enqueue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMDX_shader_enqueue.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkExecutionGraphPipelineCreateInfoAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkExecutionGraphPipelineCreateInfoAMDX.html), [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html), [VkPipelineCache](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCache.html)
