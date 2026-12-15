[**vkMergePipelineCaches**](https://docs.vulkan.org/refpages/latest/refpages/source/vkMergePipelineCaches.html) — Combine the data stores of pipeline caches

Pipeline cache objects **can** be merged using the command:

```c
// Provided by VK_VERSION_1_0
VkResult vkMergePipelineCaches(
    VkDevice device,
    VkPipelineCache dstCache,
    uint32_t srcCacheCount,
    const VkPipelineCache* pSrcCaches);
```

## Parameters

- `device` is the logical device that owns the pipeline cache objects.
- `dstCache` is the handle of the pipeline cache to merge results into.
- `srcCacheCount` is the length of the `pSrcCaches` array.
- `pSrcCaches` is a pointer to an array of pipeline cache handles, which will be merged into `dstCache`. The previous contents of `dstCache` are included after the merge.

## Description

> The details of the merge operation are implementation-dependent, but implementations **should** merge the contents of the specified pipelines and prune duplicate entries.

### Valid Usage

- `dstCache` **must** not appear in the list of source caches
- Host access to `dstCache` **must** be externally synchronized if it was not created with [VK\_PIPELINE\_CACHE\_CREATE\_INTERNALLY\_SYNCHRONIZED\_MERGE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheCreateFlagBits.html)
- `dstCache` **must** not have been created with the `headerVersion` member of [VkPipelineCacheCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheCreateInfo.html)::`pInitialData` equal to [VK\_PIPELINE\_CACHE\_HEADER\_VERSION\_DATA\_GRAPH\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheHeaderVersion.html)
- Each member of pSrcCaches **must** not have been created with the `headerVersion` member of [VkPipelineCacheCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheCreateInfo.html)::`pInitialData` equal to [VK\_PIPELINE\_CACHE\_HEADER\_VERSION\_DATA\_GRAPH\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheHeaderVersion.html)

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkPipelineCache](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCache.html)
