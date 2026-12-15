[**vkGetPipelineKeyKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPipelineKeyKHR.html) — Generate the pipeline key from pipeline creation info

To generate the key for a particular pipeline creation info, call:

```c
// Provided by VK_KHR_pipeline_binary
VkResult vkGetPipelineKeyKHR(
    VkDevice device,
    const VkPipelineCreateInfoKHR* pPipelineCreateInfo,
    VkPipelineBinaryKeyKHR* pPipelineKey);
```

## Parameters

- `device` is the logical device that creates the pipeline object.
- `pPipelineCreateInfo` is `NULL` or a pointer to a [VkPipelineCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateInfoKHR.html) structure.
- `pPipelineKey` is a pointer to a [VkPipelineBinaryKeyKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryKeyKHR.html) structure in which the resulting key is returned.

## Description

If `pPipelineCreateInfo` is `NULL`, then the implementation **must** return the global key that applies to all pipelines. If the key obtained in this way changes between saving and restoring data obtained from [vkGetPipelineBinaryDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPipelineBinaryDataKHR.html) in a different [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), then the application **must** assume that the restored data is invalid and cannot be passed to [vkCreatePipelineBinariesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreatePipelineBinariesKHR.html). Otherwise the application **can** assume the data is still valid.

If `pPipelineCreateInfo` is not `NULL`, the key obtained functions as a method to compare two pipeline creation info structures. Implementations **may** not compare parts of a pipeline creation info which would not contribute to the final binary output. If a shader module identifier is used instead of a shader module, the `pPipelineKey` generated **must** be equal to the key generated when using the shader module from which the identifier was queried. If the content of two `pPipelineKey` are equal, pipelines created with the two `pPipelineCreateInfo->pNext` create infos **must** produce the same [VkPipelineBinaryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryKHR.html) contents.

The pipeline key is distinct from pipeline binary key. Pipeline binary keys **can** only be obtained after compilation. The pipeline key is intended to optionally allow associating pipeline create info with multiple pipeline binary keys.

### Valid Usage

- The `pNext` chain of `pPipelineCreateInfo` **must** not set [VkPipelineBinaryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryInfoKHR.html)::`binaryCount` to a value greater than `0`

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_pipeline\_binary](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_pipeline_binary.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkPipelineBinaryKeyKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryKeyKHR.html), [VkPipelineCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateInfoKHR.html)
