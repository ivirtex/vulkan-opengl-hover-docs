[**vkUninitializePerformanceApiINTEL**](https://docs.vulkan.org/refpages/latest/refpages/source/vkUninitializePerformanceApiINTEL.html) — Uninitialize a device for performance queries

Once performance query operations have completed, uninitialize the device for performance queries with the call:

```c
// Provided by VK_INTEL_performance_query
void vkUninitializePerformanceApiINTEL(
    VkDevice device);
```

## Parameters

- `device` is the logical device used for the queries.

## See Also

[VK\_INTEL\_performance\_query](https://docs.vulkan.org/refpages/latest/refpages/source/VK_INTEL_performance_query.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
