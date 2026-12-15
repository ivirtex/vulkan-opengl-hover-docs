[**VkPerformanceCounterDescriptionKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterDescriptionKHR.html) — Structure providing more detailed information about a counter

The `VkPerformanceCounterDescriptionKHR` structure is defined as:

```c
// Provided by VK_KHR_performance_query
typedef struct VkPerformanceCounterDescriptionKHR {
    VkStructureType sType;
    void* pNext;
    VkPerformanceCounterDescriptionFlagsKHR flags;
    char name[VK_MAX_DESCRIPTION_SIZE];
    char category[VK_MAX_DESCRIPTION_SIZE];
    char description[VK_MAX_DESCRIPTION_SIZE];
} VkPerformanceCounterDescriptionKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkPerformanceCounterDescriptionFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterDescriptionFlagBitsKHR.html) indicating the usage behavior for the counter.
- `name` is an array of size [VK\_MAX\_DESCRIPTION\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_DESCRIPTION_SIZE.html), containing a null-terminated UTF-8 string specifying the name of the counter.
- `category` is an array of size [VK\_MAX\_DESCRIPTION\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_DESCRIPTION_SIZE.html), containing a null-terminated UTF-8 string specifying the category of the counter.
- `description` is an array of size [VK\_MAX\_DESCRIPTION\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_DESCRIPTION_SIZE.html), containing a null-terminated UTF-8 string specifying the description of the counter.

## See Also

[VK\_KHR\_performance\_query](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_performance_query.html), [VkPerformanceCounterDescriptionFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterDescriptionFlagsKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkEnumeratePhysicalDeviceQueueFamilyPerformanceQueryCountersKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkEnumeratePhysicalDeviceQueueFamilyPerformanceQueryCountersKHR.html)
