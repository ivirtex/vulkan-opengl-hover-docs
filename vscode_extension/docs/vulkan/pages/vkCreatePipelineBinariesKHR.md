[**vkCreatePipelineBinariesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreatePipelineBinariesKHR.html) — Create pipeline binaries from a pipeline or previously retrieved data

To create pipeline binary objects, call:

```c
// Provided by VK_KHR_pipeline_binary
VkResult vkCreatePipelineBinariesKHR(
    VkDevice device,
    const VkPipelineBinaryCreateInfoKHR* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkPipelineBinaryHandlesInfoKHR* pBinaries);
```

## Parameters

- `device` is the logical device that creates the pipeline binary objects.
- `pCreateInfo` is a pointer to a [VkPipelineBinaryCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryCreateInfoKHR.html) structure that contains the data to create the pipeline binaries from.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pBinaries` is a pointer to a [VkPipelineBinaryHandlesInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryHandlesInfoKHR.html) structure in which the resulting pipeline binaries are returned.

## Description

The implementation will attempt to create all pipeline binaries. If creation fails for any pipeline binary, then:

- The corresponding entry in the `pPipelineBinaries` output array will be filled with [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html).
- The [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) returned by [vkCreatePipelineBinariesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreatePipelineBinariesKHR.html) will contain the error value for the first entry in the output array in `pBinaries` containing [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html).

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_PIPELINE_BINARY_MISSING_KHR`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_pipeline\_binary](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_pipeline_binary.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkPipelineBinaryCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryCreateInfoKHR.html), [VkPipelineBinaryHandlesInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryHandlesInfoKHR.html)
