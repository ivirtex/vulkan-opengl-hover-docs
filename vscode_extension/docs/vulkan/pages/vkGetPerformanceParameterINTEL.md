[**vkGetPerformanceParameterINTEL**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPerformanceParameterINTEL.html) — Query performance capabilities of the device

Some performance query features of a device can be discovered with the call:

```c
// Provided by VK_INTEL_performance_query
VkResult vkGetPerformanceParameterINTEL(
    VkDevice device,
    VkPerformanceParameterTypeINTEL parameter,
    VkPerformanceValueINTEL* pValue);
```

## Parameters

- `device` is the logical device to query.
- `parameter` is the parameter to query.
- `pValue` is a pointer to a [VkPerformanceValueINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceValueINTEL.html) structure in which the type and value of the parameter are returned.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_TOO_MANY_OBJECTS`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_INTEL\_performance\_query](https://docs.vulkan.org/refpages/latest/refpages/source/VK_INTEL_performance_query.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkPerformanceParameterTypeINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceParameterTypeINTEL.html), [VkPerformanceValueINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceValueINTEL.html)
