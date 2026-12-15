[**VkPerformanceValueINTEL**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceValueINTEL.html) — Container for value and types of parameters that can be queried

The `VkPerformanceValueINTEL` structure is defined as:

```c
// Provided by VK_INTEL_performance_query
typedef struct VkPerformanceValueINTEL {
    VkPerformanceValueTypeINTEL type;
    VkPerformanceValueDataINTEL data;
} VkPerformanceValueINTEL;
```

## Members

- `type` is a [VkPerformanceValueTypeINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceValueTypeINTEL.html) value specifying the type of the returned data.
- `data` is a [VkPerformanceValueDataINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceValueDataINTEL.html) union specifying the value of the returned data.

## See Also

[VK\_INTEL\_performance\_query](https://docs.vulkan.org/refpages/latest/refpages/source/VK_INTEL_performance_query.html), [VkPerformanceValueDataINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceValueDataINTEL.html), [VkPerformanceValueTypeINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceValueTypeINTEL.html), [vkGetPerformanceParameterINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPerformanceParameterINTEL.html)
