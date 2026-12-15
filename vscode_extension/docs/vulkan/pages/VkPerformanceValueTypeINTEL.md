[**VkPerformanceValueTypeINTEL**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceValueTypeINTEL.html) — Type of the parameters that can be queried

Possible values of [VkPerformanceValueINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceValueINTEL.html)::`type`, specifying the type of the data returned in [VkPerformanceValueINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceValueINTEL.html)::`data`, are:

- [VK\_PERFORMANCE\_VALUE\_TYPE\_UINT32\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceValueTypeINTEL.html) specifies that unsigned 32-bit integer data is returned in `data.value32`.
- [VK\_PERFORMANCE\_VALUE\_TYPE\_UINT64\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceValueTypeINTEL.html) specifies that unsigned 64-bit integer data is returned in `data.value64`.
- [VK\_PERFORMANCE\_VALUE\_TYPE\_FLOAT\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceValueTypeINTEL.html) specifies that floating-point data is returned in `data.valueFloat`.
- [VK\_PERFORMANCE\_VALUE\_TYPE\_BOOL\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceValueTypeINTEL.html) specifies that [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html) data is returned in `data.valueBool`.
- [VK\_PERFORMANCE\_VALUE\_TYPE\_STRING\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceValueTypeINTEL.html) specifies that a pointer to a null-terminated UTF-8 string is returned in `data.valueString`. The pointer is valid for the lifetime of the `device` parameter passed to [vkGetPerformanceParameterINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPerformanceParameterINTEL.html).

```c
// Provided by VK_INTEL_performance_query
typedef enum VkPerformanceValueTypeINTEL {
    VK_PERFORMANCE_VALUE_TYPE_UINT32_INTEL = 0,
    VK_PERFORMANCE_VALUE_TYPE_UINT64_INTEL = 1,
    VK_PERFORMANCE_VALUE_TYPE_FLOAT_INTEL = 2,
    VK_PERFORMANCE_VALUE_TYPE_BOOL_INTEL = 3,
    VK_PERFORMANCE_VALUE_TYPE_STRING_INTEL = 4,
} VkPerformanceValueTypeINTEL;
```

## See Also

[VK\_INTEL\_performance\_query](https://docs.vulkan.org/refpages/latest/refpages/source/VK_INTEL_performance_query.html), [VkPerformanceValueINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceValueINTEL.html)
