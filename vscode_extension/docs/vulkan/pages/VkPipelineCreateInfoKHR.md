[**VkPipelineCreateInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateInfoKHR.html) — Structure specifying a pipeline createinfo chain

The `VkPipelineCreateInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_pipeline_binary
typedef struct VkPipelineCreateInfoKHR {
    VkStructureType sType;
    void* pNext;
} VkPipelineCreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is a pointer to a structure extending this structure.

### Valid Usage

- `pNext` **must** be a pointer to a valid instance of [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html), [VkExecutionGraphPipelineCreateInfoAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkExecutionGraphPipelineCreateInfoAMDX.html), [VkRayTracingPipelineCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoKHR.html), or [VkComputePipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkComputePipelineCreateInfo.html)

## See Also

[VK\_KHR\_pipeline\_binary](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_pipeline_binary.html), [VkPipelineBinaryCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryCreateInfoKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetPipelineKeyKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPipelineKeyKHR.html)
