[**vkGetExecutionGraphPipelineNodeIndexAMDX**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetExecutionGraphPipelineNodeIndexAMDX.html) — Query internal id of a node in an execution graph

To query the internal node index for a particular node in an execution graph, call:

```c
// Provided by VK_AMDX_shader_enqueue
VkResult vkGetExecutionGraphPipelineNodeIndexAMDX(
    VkDevice device,
    VkPipeline executionGraph,
    const VkPipelineShaderStageNodeCreateInfoAMDX* pNodeInfo,
    uint32_t* pNodeIndex);
```

## Parameters

- `device` is the logical device that `executionGraph` was created on.
- `executionGraph` is the execution graph pipeline to query the internal node index for.
- `pNodeInfo` is a pointer to a [VkPipelineShaderStageNodeCreateInfoAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageNodeCreateInfoAMDX.html) structure identifying the name and index of the node to query.
- `pNodeIndex` is the returned internal node index of the identified node.

## Description

Once this function returns, the contents of `pNodeIndex` contain the internal node index of the identified node.

### Valid Usage

- `pNodeInfo->pName` **must** not be `NULL`
- `pNodeInfo->index` **must** not be [VK\_SHADER\_INDEX\_UNUSED\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SHADER_INDEX_UNUSED_AMDX.html)
- There **must** be a node in `executionGraph` with a shader name and index equal to `pNodeInfo->pName` and `pNodeInfo->index`

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_AMDX\_shader\_enqueue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMDX_shader_enqueue.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html), [VkPipelineShaderStageNodeCreateInfoAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageNodeCreateInfoAMDX.html)
