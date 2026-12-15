[**vkCreateDataGraphPipelinesARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDataGraphPipelinesARM.html) — Create data graph pipeline objects

To create data graph pipelines, call:

```c
// Provided by VK_ARM_data_graph
VkResult vkCreateDataGraphPipelinesARM(
    VkDevice device,
    VkDeferredOperationKHR deferredOperation,
    VkPipelineCache pipelineCache,
    uint32_t createInfoCount,
    const VkDataGraphPipelineCreateInfoARM* pCreateInfos,
    const VkAllocationCallbacks* pAllocator,
    VkPipeline* pPipelines);
```

## Parameters

- `device` is the logical device that creates the data graph pipelines.
- `deferredOperation` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) or the handle of a valid [VkDeferredOperationKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeferredOperationKHR.html) [request deferral](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#deferred-host-operations-requesting) object for this command.
- `pipelineCache` is either [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), indicating that pipeline caching is disabled; or the handle of a valid [pipeline cache](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-cache) object, in which case use of that cache is enabled for the duration of the command.
- `createInfoCount` is the length of the `pCreateInfos` and `pPipelines` arrays.
- `pCreateInfos` is a pointer to an array of [VkDataGraphPipelineCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineCreateInfoARM.html) structures.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pPipelines` is a pointer to an array of [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html) handles in which the resulting data graph pipelines objects are returned.

## Description

The implementation will create a pipeline in each element of `pPipelines` from the corresponding element of `pCreateInfos`. If the creation of any pipeline fails, that pipeline will be set to [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html).

### Valid Usage

- The [`dataGraph`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-dataGraph) feature **must** be enabled
- `device` **must** support at least one queue family with the [VK\_QUEUE\_DATA\_GRAPH\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) capability
- `deferredOperation` **must** be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html)
- If `deferredOperation` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), the `flags` member of elements of `pCreateInfos` **must** not include [VK\_PIPELINE\_CREATE\_EARLY\_RETURN\_ON\_FAILURE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
- If at least one of the [VkDataGraphPipelineCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineCreateInfoARM.html) includes a [VkDataGraphPipelineIdentifierCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineIdentifierCreateInfoARM.html) structure in its `pNext` chain then `pipelineCache` **must** not be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html)
- If `pipelineCache` was created with [VK\_PIPELINE\_CACHE\_CREATE\_EXTERNALLY\_SYNCHRONIZED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheCreateFlagBits.html), host access to `pipelineCache` **must** be [externally synchronized](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-threadingbehavior)

### Return Codes

On success, this command returns

`VK_PIPELINE_COMPILE_REQUIRED_EXT`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDataGraphPipelineCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineCreateInfoARM.html), [VkDeferredOperationKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeferredOperationKHR.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html), [VkPipelineCache](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCache.html)
