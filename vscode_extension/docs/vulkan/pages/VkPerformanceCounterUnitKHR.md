[**VkPerformanceCounterUnitKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterUnitKHR.html) — Supported counter unit types

Performance counters have an associated unit. This unit describes how to interpret the performance counter result.

The performance counter unit types which **may** be returned in [VkPerformanceCounterKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterKHR.html)::`unit` are:

```c
// Provided by VK_KHR_performance_query
typedef enum VkPerformanceCounterUnitKHR {
    VK_PERFORMANCE_COUNTER_UNIT_GENERIC_KHR = 0,
    VK_PERFORMANCE_COUNTER_UNIT_PERCENTAGE_KHR = 1,
    VK_PERFORMANCE_COUNTER_UNIT_NANOSECONDS_KHR = 2,
    VK_PERFORMANCE_COUNTER_UNIT_BYTES_KHR = 3,
    VK_PERFORMANCE_COUNTER_UNIT_BYTES_PER_SECOND_KHR = 4,
    VK_PERFORMANCE_COUNTER_UNIT_KELVIN_KHR = 5,
    VK_PERFORMANCE_COUNTER_UNIT_WATTS_KHR = 6,
    VK_PERFORMANCE_COUNTER_UNIT_VOLTS_KHR = 7,
    VK_PERFORMANCE_COUNTER_UNIT_AMPS_KHR = 8,
    VK_PERFORMANCE_COUNTER_UNIT_HERTZ_KHR = 9,
    VK_PERFORMANCE_COUNTER_UNIT_CYCLES_KHR = 10,
} VkPerformanceCounterUnitKHR;
```

## Description

- [VK\_PERFORMANCE\_COUNTER\_UNIT\_GENERIC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterUnitKHR.html) - the performance counter unit is a generic data point.
- [VK\_PERFORMANCE\_COUNTER\_UNIT\_PERCENTAGE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterUnitKHR.html) - the performance counter unit is a percentage (%).
- [VK\_PERFORMANCE\_COUNTER\_UNIT\_NANOSECONDS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterUnitKHR.html) - the performance counter unit is a value of nanoseconds (ns).
- [VK\_PERFORMANCE\_COUNTER\_UNIT\_BYTES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterUnitKHR.html) - the performance counter unit is a value of bytes.
- [VK\_PERFORMANCE\_COUNTER\_UNIT\_BYTES\_PER\_SECOND\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterUnitKHR.html) - the performance counter unit is a value of bytes/s.
- [VK\_PERFORMANCE\_COUNTER\_UNIT\_KELVIN\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterUnitKHR.html) - the performance counter unit is a temperature reported in Kelvin.
- [VK\_PERFORMANCE\_COUNTER\_UNIT\_WATTS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterUnitKHR.html) - the performance counter unit is a value of watts (W).
- [VK\_PERFORMANCE\_COUNTER\_UNIT\_VOLTS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterUnitKHR.html) - the performance counter unit is a value of volts (V).
- [VK\_PERFORMANCE\_COUNTER\_UNIT\_AMPS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterUnitKHR.html) - the performance counter unit is a value of amps (A).
- [VK\_PERFORMANCE\_COUNTER\_UNIT\_HERTZ\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterUnitKHR.html) - the performance counter unit is a value of hertz (Hz).
- [VK\_PERFORMANCE\_COUNTER\_UNIT\_CYCLES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterUnitKHR.html) - the performance counter unit is a value of cycles.

## See Also

[VK\_KHR\_performance\_query](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_performance_query.html), [VkPerformanceCounterKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterKHR.html)
