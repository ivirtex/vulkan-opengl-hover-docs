[**VkPerformanceCounterKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterKHR.html) — Structure providing information about a counter

The `VkPerformanceCounterKHR` structure is defined as:

```c
// Provided by VK_KHR_performance_query
typedef struct VkPerformanceCounterKHR {
    VkStructureType sType;
    void* pNext;
    VkPerformanceCounterUnitKHR unit;
    VkPerformanceCounterScopeKHR scope;
    VkPerformanceCounterStorageKHR storage;
    uint8_t uuid[VK_UUID_SIZE];
} VkPerformanceCounterKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `unit` is a [VkPerformanceCounterUnitKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterUnitKHR.html) specifying the unit that the counter data will record.
- `scope` is a [VkPerformanceCounterScopeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterScopeKHR.html) specifying the scope that the counter belongs to.
- `storage` is a [VkPerformanceCounterStorageKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterStorageKHR.html) specifying the storage type that the counter’s data uses.
- `uuid` is an array of size [VK\_UUID\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_UUID_SIZE.html), containing 8-bit values that represent a universally unique identifier for the counter of the physical device.

## See Also

[VK\_KHR\_performance\_query](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_performance_query.html), [VkPerformanceCounterScopeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterScopeKHR.html), [VkPerformanceCounterStorageKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterStorageKHR.html), [VkPerformanceCounterUnitKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterUnitKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkEnumeratePhysicalDeviceQueueFamilyPerformanceQueryCountersKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkEnumeratePhysicalDeviceQueueFamilyPerformanceQueryCountersKHR.html)
