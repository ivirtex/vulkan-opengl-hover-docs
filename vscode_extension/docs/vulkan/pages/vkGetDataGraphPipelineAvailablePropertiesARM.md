[**vkGetDataGraphPipelineAvailablePropertiesARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDataGraphPipelineAvailablePropertiesARM.html) — Query available properties of a data graph pipeline

To query the properties of a data graph pipeline that can be obtained, call:

```c
// Provided by VK_ARM_data_graph
VkResult vkGetDataGraphPipelineAvailablePropertiesARM(
    VkDevice device,
    const VkDataGraphPipelineInfoARM* pPipelineInfo,
    uint32_t* pPropertiesCount,
    VkDataGraphPipelinePropertyARM* pProperties);
```

## Parameters

- `device` is the logical device that created the data graph pipeline.
- `pPipelineInfo` is a [VkDataGraphPipelineInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineInfoARM.html) that describes the [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html) being queried.
- `pPropertiesCount` is a pointer to an integer related to the number of properties available or queried, as described below.
- `pProperties` is either `NULL` or a pointer to an array of [VkDataGraphPipelinePropertyARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyARM.html) enums.

## Description

If `pProperties` is `NULL`, then the number of properties associated with the data graph pipeline is returned in `pPropertiesCount`. Otherwise, `pPropertiesCount` **must** point to a variable set by the user to the number of elements in the `pProperties` array, and on return the variable is overwritten with the number of enums actually written to `pProperties`. If `pPropertiesCount` is less than the number of properties associated with the data graph pipeline, at most `pPropertiesCount` structures will be written, and [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned instead of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), to indicate that not all the available properties were returned.

### Valid Usage

- The `dataGraphPipeline` member of `pPipelineInfo` **must** have been created with `device`

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkDataGraphPipelineInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineInfoARM.html), [VkDataGraphPipelinePropertyARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyARM.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
