[**VkPerformanceCounterARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterARM.html) — Structure providing information about a counter

The `VkPerformanceCounterARM` structure is defined as:

```c
// Provided by VK_ARM_performance_counters_by_region
typedef struct VkPerformanceCounterARM {
    VkStructureType sType;
    void* pNext;
    uint32_t counterID;
} VkPerformanceCounterARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `counterID` is an identifier for the counter of the physical device.

## See Also

[VK\_ARM\_performance\_counters\_by\_region](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_performance_counters_by_region.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkEnumeratePhysicalDeviceQueueFamilyPerformanceCountersByRegionARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkEnumeratePhysicalDeviceQueueFamilyPerformanceCountersByRegionARM.html)
