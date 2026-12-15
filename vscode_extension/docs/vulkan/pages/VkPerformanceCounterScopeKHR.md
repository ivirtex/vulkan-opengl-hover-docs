[**VkPerformanceCounterScopeKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterScopeKHR.html) — Supported counter scope types

Performance counters have an associated scope. This scope describes the granularity of a performance counter.

The performance counter scope types which **may** be returned in [VkPerformanceCounterKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterKHR.html)::`scope` are:

```c
// Provided by VK_KHR_performance_query
typedef enum VkPerformanceCounterScopeKHR {
    VK_PERFORMANCE_COUNTER_SCOPE_COMMAND_BUFFER_KHR = 0,
    VK_PERFORMANCE_COUNTER_SCOPE_RENDER_PASS_KHR = 1,
    VK_PERFORMANCE_COUNTER_SCOPE_COMMAND_KHR = 2,
  // VK_QUERY_SCOPE_COMMAND_BUFFER_KHR is a legacy alias
    VK_QUERY_SCOPE_COMMAND_BUFFER_KHR = VK_PERFORMANCE_COUNTER_SCOPE_COMMAND_BUFFER_KHR,
  // VK_QUERY_SCOPE_RENDER_PASS_KHR is a legacy alias
    VK_QUERY_SCOPE_RENDER_PASS_KHR = VK_PERFORMANCE_COUNTER_SCOPE_RENDER_PASS_KHR,
  // VK_QUERY_SCOPE_COMMAND_KHR is a legacy alias
    VK_QUERY_SCOPE_COMMAND_KHR = VK_PERFORMANCE_COUNTER_SCOPE_COMMAND_KHR,
} VkPerformanceCounterScopeKHR;
```

## Description

- [VK\_PERFORMANCE\_COUNTER\_SCOPE\_COMMAND\_BUFFER\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterScopeKHR.html) - the performance counter scope is a single complete command buffer.
- [VK\_PERFORMANCE\_COUNTER\_SCOPE\_RENDER\_PASS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterScopeKHR.html) - the performance counter scope is zero or more complete render passes. The performance query containing the performance counter **must** begin and end outside a render pass instance.
- [VK\_PERFORMANCE\_COUNTER\_SCOPE\_COMMAND\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterScopeKHR.html) - the performance counter scope is zero or more commands.

## See Also

[VK\_KHR\_performance\_query](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_performance_query.html), [VkPerformanceCounterKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterKHR.html)
