[**vkInitializePerformanceApiINTEL**](https://docs.vulkan.org/refpages/latest/refpages/source/vkInitializePerformanceApiINTEL.html) — Initialize a device for performance queries

Prior to creating a performance query pool, initialize the device for performance queries with the call:

```c
// Provided by VK_INTEL_performance_query
VkResult vkInitializePerformanceApiINTEL(
    VkDevice device,
    const VkInitializePerformanceApiInfoINTEL* pInitializeInfo);
```

## Parameters

- `device` is the logical device used for the queries.
- `pInitializeInfo` is a pointer to a [VkInitializePerformanceApiInfoINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkInitializePerformanceApiInfoINTEL.html) structure specifying initialization parameters.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_TOO_MANY_OBJECTS`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_INTEL\_performance\_query](https://docs.vulkan.org/refpages/latest/refpages/source/VK_INTEL_performance_query.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkInitializePerformanceApiInfoINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkInitializePerformanceApiInfoINTEL.html)
