[**vkGetPipelineBinaryDataKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPipelineBinaryDataKHR.html) — Get the data store from a pipeline binary

Data **can** be retrieved from a pipeline binary object using the command:

```c
// Provided by VK_KHR_pipeline_binary
VkResult vkGetPipelineBinaryDataKHR(
    VkDevice device,
    const VkPipelineBinaryDataInfoKHR* pInfo,
    VkPipelineBinaryKeyKHR* pPipelineBinaryKey,
    size_t* pPipelineBinaryDataSize,
    void* pPipelineBinaryData);
```

## Parameters

- `device` is the logical device that created the pipeline binary.
- `pInfo` is a pointer to a [VkPipelineBinaryDataInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryDataInfoKHR.html) structure which describes the pipeline binary to get data from.
- `pPipelineBinaryKey` is a pointer to a [VkPipelineBinaryKeyKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryKeyKHR.html) structure where the key for this binary will be written.
- `pPipelineBinaryDataSize` is a pointer to a `size_t` value related to the amount of data in the pipeline binary, as described below.
- `pPipelineBinaryData` is either `NULL` or a pointer to a buffer.

## Description

If `pPipelineBinaryData` is `NULL`, then the size of the data, in bytes, that is required to store the binary is returned in `pPipelineBinaryDataSize`. Otherwise, `pPipelineBinaryDataSize` **must** contain the size of the buffer, in bytes, pointed to by `pPipelineBinaryData`, and on return `pPipelineBinaryDataSize` is overwritten with the size of the data, in bytes, that is required to store the binary. If `pPipelineBinaryDataSize` is less than the size that is required to store the binary, nothing is written to `pPipelineBinaryData` and [VK\_ERROR\_NOT\_ENOUGH\_SPACE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned, instead of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

If the call returns one of the success return codes, the pipeline binary key is written to `pPipelineBinaryKey`, regardless of whether `pPipelineBinaryData` is `NULL` or not.

If [pipelineBinaryCompressedData](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-pipelineBinaryCompressedData) is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), implementations **should** not return compressed pipeline binary data to the application.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_NOT_ENOUGH_SPACE_KHR`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_pipeline\_binary](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_pipeline_binary.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkPipelineBinaryDataInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryDataInfoKHR.html), [VkPipelineBinaryKeyKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryKeyKHR.html)
