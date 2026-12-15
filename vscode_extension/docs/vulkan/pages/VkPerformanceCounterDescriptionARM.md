[**VkPerformanceCounterDescriptionARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterDescriptionARM.html) — Structure providing more detailed information about a counter

The `VkPerformanceCounterDescriptionARM` structure is defined as:

```c
// Provided by VK_ARM_performance_counters_by_region
typedef struct VkPerformanceCounterDescriptionARM {
    VkStructureType sType;
    void* pNext;
    VkPerformanceCounterDescriptionFlagsARM flags;
    char name[VK_MAX_DESCRIPTION_SIZE];
} VkPerformanceCounterDescriptionARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `name` is an array of size [VK\_MAX\_DESCRIPTION\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_DESCRIPTION_SIZE.html), containing a null-terminated UTF-8 string specifying the name of the counter.

## See Also

[VK\_ARM\_performance\_counters\_by\_region](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_performance_counters_by_region.html), [VkPerformanceCounterDescriptionFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterDescriptionFlagsARM.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkEnumeratePhysicalDeviceQueueFamilyPerformanceCountersByRegionARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkEnumeratePhysicalDeviceQueueFamilyPerformanceCountersByRegionARM.html)
