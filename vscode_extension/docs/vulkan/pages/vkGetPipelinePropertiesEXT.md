[**vkGetPipelinePropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPipelinePropertiesEXT.html) — Query pipeline properties

To query the pipeline properties call:

```c
// Provided by VK_EXT_pipeline_properties
VkResult vkGetPipelinePropertiesEXT(
    VkDevice device,
    const VkPipelineInfoKHR* pPipelineInfo,
    VkBaseOutStructure* pPipelineProperties);
```

## Parameters

- `device` is the logical device that created the pipeline.
- `pPipelineInfo` is a pointer to a [VkPipelineInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineInfoEXT.html) structure which describes the pipeline being queried.
- `pPipelineProperties` is a pointer to a [VkBaseOutStructure](https://docs.vulkan.org/refpages/latest/refpages/source/VkBaseOutStructure.html) structure in which the pipeline properties will be written.

## Description

To query a pipeline’s `pipelineIdentifier` pass a [VkPipelinePropertiesIdentifierEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelinePropertiesIdentifierEXT.html) structure in `pPipelineProperties`. Each pipeline is associated with a `pipelineIdentifier` and the identifier is implementation specific.

### Valid Usage

- The `pipeline` member of `pPipelineInfo` **must** have been created with `device`
- `pPipelineProperties` **must** be a valid pointer to a [VkPipelinePropertiesIdentifierEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelinePropertiesIdentifierEXT.html) structure
- The [`pipelinePropertiesIdentifier`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-pipelinePropertiesIdentifier) feature **must** be enabled

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_pipeline\_properties](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_pipeline_properties.html), [VkBaseOutStructure](https://docs.vulkan.org/refpages/latest/refpages/source/VkBaseOutStructure.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkPipelineInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineInfoKHR.html)
