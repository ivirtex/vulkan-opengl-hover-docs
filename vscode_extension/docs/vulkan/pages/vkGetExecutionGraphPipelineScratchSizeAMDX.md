[**vkGetExecutionGraphPipelineScratchSizeAMDX**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetExecutionGraphPipelineScratchSizeAMDX.html) — Query scratch space required to dispatch an execution graph

To query the scratch space required to dispatch an execution graph, call:

```c
// Provided by VK_AMDX_shader_enqueue
VkResult vkGetExecutionGraphPipelineScratchSizeAMDX(
    VkDevice device,
    VkPipeline executionGraph,
    VkExecutionGraphPipelineScratchSizeAMDX* pSizeInfo);
```

## Parameters

- `device` is the logical device that `executionGraph` was created on.
- `executionGraph` is the execution graph pipeline to query the scratch space for.
- `pSizeInfo` is a pointer to a [VkExecutionGraphPipelineScratchSizeAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkExecutionGraphPipelineScratchSizeAMDX.html) structure that will contain the required scratch size.

## Description

After this function returns, information about the scratch space required will be returned in `pSizeInfo`.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_AMDX\_shader\_enqueue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMDX_shader_enqueue.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkExecutionGraphPipelineScratchSizeAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkExecutionGraphPipelineScratchSizeAMDX.html), [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html)
