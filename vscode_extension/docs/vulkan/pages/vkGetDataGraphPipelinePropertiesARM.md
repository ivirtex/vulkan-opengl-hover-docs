[**vkGetDataGraphPipelinePropertiesARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDataGraphPipelinePropertiesARM.html) — Query properties of a data graph pipeline

To query properties of a data graph pipeline, call:

```c
// Provided by VK_ARM_data_graph
VkResult vkGetDataGraphPipelinePropertiesARM(
    VkDevice device,
    const VkDataGraphPipelineInfoARM* pPipelineInfo,
    uint32_t propertiesCount,
    VkDataGraphPipelinePropertyQueryResultARM* pProperties);
```

## Parameters

- `device` is the logical device that created the data graph pipeline.
- `pPipelineInfo` is a [VkDataGraphPipelineInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineInfoARM.html) that describes the [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html) being queried.
- `propertiesCount` is the length of the `pProperties` array.
- `pProperties` is a pointer to an array of [VkDataGraphPipelinePropertyQueryResultARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyQueryResultARM.html) structures.

### Valid Usage

- The `dataGraphPipeline` member of `pPipelineInfo` **must** have been created with `device`
- There **must** not be two or more structures in the `pProperties` array with the same [VkDataGraphPipelinePropertyQueryResultARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyQueryResultARM.html)::`property`
- If `pProperties` includes a [VkDataGraphPipelinePropertyQueryResultARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyQueryResultARM.html) whose `property` member is [VK\_DATA\_GRAPH\_PIPELINE\_PROPERTY\_NEURAL\_ACCELERATOR\_STATISTICS\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyARM.html) then `dataGraphPipeline` **must** have been created with a [VkDataGraphPipelineNeuralStatisticsCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNeuralStatisticsCreateInfoARM.html) whose `allowNeuralStatistics` member was [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) included in the `pNext` chain of [VkDataGraphPipelineCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineCreateInfoARM.html).

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkDataGraphPipelineInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineInfoARM.html), [VkDataGraphPipelinePropertyQueryResultARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyQueryResultARM.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
