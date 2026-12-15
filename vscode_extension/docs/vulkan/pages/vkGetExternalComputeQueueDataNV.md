[**vkGetExternalComputeQueueDataNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetExternalComputeQueueDataNV.html) — Retrieves data necessary for compatible external API initialization

To query the implementation-specific data that must be passed to compatible external APIs during their initialization process, call:

```c
// Provided by VK_NV_external_compute_queue
void vkGetExternalComputeQueueDataNV(
    VkExternalComputeQueueNV externalQueue,
    VkExternalComputeQueueDataParamsNV* params,
    void* pData);
```

## Parameters

- `externalQueue` is the [VkExternalComputeQueueNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalComputeQueueNV.html) to query the data for.
- `params` is a pointer to a [VkExternalComputeQueueDataParamsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalComputeQueueDataParamsNV.html) structure specifying parameters required for retrieval of the implementation-specific data.
- `pData` is a pointer to application-allocated memory in which the requested data will be returned.

### Valid Usage

- `pData` **must** be at least the size specified by the externalDataSize field in the [VkPhysicalDeviceExternalComputeQueuePropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalComputeQueuePropertiesNV.html) structure

## See Also

[VK\_NV\_external\_compute\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_external_compute_queue.html), [VkExternalComputeQueueDataParamsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalComputeQueueDataParamsNV.html), [VkExternalComputeQueueNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalComputeQueueNV.html)
