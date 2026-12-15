[**VkPipelineBinaryCreateInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryCreateInfoKHR.html) — Structure specifying where to retrieve data for pipeline binary creation

The `VkPipelineBinaryCreateInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_pipeline_binary
typedef struct VkPipelineBinaryCreateInfoKHR {
    VkStructureType sType;
    const void* pNext;
    const VkPipelineBinaryKeysAndDataKHR* pKeysAndDataInfo;
    VkPipeline pipeline;
    const VkPipelineCreateInfoKHR* pPipelineCreateInfo;
} VkPipelineBinaryCreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `pKeysAndDataInfo` is `NULL` or a pointer to a [VkPipelineBinaryKeysAndDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryKeysAndDataKHR.html) structure that contains keys and data to create the pipeline binaries from.
- `pipeline` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) or a `VkPipeline` that contains data to create the pipeline binaries from.
- `pPipelineCreateInfo` is `NULL` or a pointer to a [VkPipelineCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateInfoKHR.html) structure with the pipeline creation info. This is used to probe the implementation’s internal cache for pipeline binaries.

## Description

When `pPipelineCreateInfo` is not `NULL`, an implementation will attempt to retrieve pipeline binary data from an internal cache external to the application if [`pipelineBinaryInternalCache`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-pipelineBinaryInternalCache) is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html). Applications **can** use this to determine if a pipeline **can** be created without compilation. If the implementation fails to create a pipeline binary due to missing an internal cache entry, [VK\_PIPELINE\_BINARY\_MISSING\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) is returned. If creation succeeds, the resulting binary **can** be used to create a pipeline. [VK\_PIPELINE\_BINARY\_MISSING\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) **may** be returned for any reason in this situation, even if creating a pipeline binary with the same parameters that succeeded earlier.

If [`pipelineBinaryPrecompiledInternalCache`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-pipelineBinaryPrecompiledInternalCache) is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), the implementation **may** be able to create pipeline binaries even when `pPipelineCreateInfo` has not been used to create binaries before by the application.

> On some platforms, internal pipeline caches may be pre-populated before running the application.

### Valid Usage

- If `pipeline` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), `pipeline` **must** have been created with [VK\_PIPELINE\_CREATE\_2\_CAPTURE\_DATA\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html)
- If `pipeline` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), [vkReleaseCapturedPipelineDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkReleaseCapturedPipelineDataKHR.html) **must** not have been called on `pipeline` prior to this command
- If [`pipelineBinaryInternalCache`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-pipelineBinaryInternalCache) is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html) pPipelineCreateInfo **must** be `NULL`
- If `device` was created with [VkDevicePipelineBinaryInternalCacheControlKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevicePipelineBinaryInternalCacheControlKHR.html)::`disableInternalCache` set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), `pPipelineCreateInfo` **must** be `NULL`
- One and only one of `pKeysAndDataInfo`, `pipeline`, or `pPipelineCreateInfo` **must** be non-`NULL`
- If `pPipelineCreateInfo` is not `NULL`, the `pNext` chain of `pPipelineCreateInfo` **must** not set [VkPipelineBinaryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryInfoKHR.html)::`binaryCount` to a value greater than `0`

## See Also

[VK\_KHR\_pipeline\_binary](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_pipeline_binary.html), [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html), [VkPipelineBinaryKeysAndDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryKeysAndDataKHR.html), [VkPipelineCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateInfoKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreatePipelineBinariesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreatePipelineBinariesKHR.html)
