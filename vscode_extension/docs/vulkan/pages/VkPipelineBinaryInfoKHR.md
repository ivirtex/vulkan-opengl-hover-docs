[**VkPipelineBinaryInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryInfoKHR.html) — Structure specifying pipeline binaries to use during pipeline creation

The `VkPipelineBinaryInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_pipeline_binary
typedef struct VkPipelineBinaryInfoKHR {
    VkStructureType sType;
    const void* pNext;
    uint32_t binaryCount;
    const VkPipelineBinaryKHR* pPipelineBinaries;
} VkPipelineBinaryInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `binaryCount` is the number of elements in the `pPipelineBinaries` array.
- `pPipelineBinaries` is a pointer to an array of [VkPipelineBinaryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryKHR.html) handles.

## Description

If a `VkPipelineBinaryInfoKHR` structure with a `binaryCount` greater than 0 is included in the `pNext` chain of any `Vk*PipelineCreateInfo` structure when creating a pipeline, implementations **must** use the data in `pPipelineBinaries` instead of recalculating it. Any shader module identifiers, shader modules, or chained [VkShaderModuleCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateInfo.html) structures declared in [VkPipelineShaderStageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateInfo.html) instances are ignored. Any [VkShaderDescriptorSetAndBindingMappingInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderDescriptorSetAndBindingMappingInfoEXT.html) in the `pNext` chains of [VkPipelineShaderStageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateInfo.html) instances are ignored.

If this structure is not included in the `pNext` chain, it is equivalent to specifying this structure with a `binaryCount` of `0`.

### Valid Usage

- `binaryCount` and the order of the elements in `pPipelineBinaries` **must** exactly match that returned by [vkCreatePipelineBinariesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreatePipelineBinariesKHR.html) for the matching `Vk*PipelineCreateInfo` structure and its `pNext` chain, ignoring the presence of the `VkPipelineBinaryInfoKHR` structure, the presence of the [VK\_PIPELINE\_CREATE\_2\_CAPTURE\_DATA\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) flag, and absence of any shader module identifiers, shader modules, or `VkShaderModuleCreateInfo` structures, for the same [global pipeline key](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#global-pipeline-key), from either:

  - [VkPipelineBinaryCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryCreateInfoKHR.html)::`pPipelineCreateInfo`, or
  - [VkPipelineBinaryCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryCreateInfoKHR.html)::`pipeline`

## See Also

[VK\_KHR\_pipeline\_binary](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_pipeline_binary.html), [VkPipelineBinaryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
